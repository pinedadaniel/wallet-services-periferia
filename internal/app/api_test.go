package app_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pinedadaniel/wallet-service/internal/app"
)

// These tests exercise the API end to end through the production wiring
// (router, handlers, use cases and in-memory repository).

type accountBody struct {
	ID      string `json:"id"`
	Owner   string `json:"owner"`
	Balance int64  `json:"balance"`
}

type transferBody struct {
	ID            string `json:"id"`
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        int64  `json:"amount"`
	CreatedAt     string `json:"created_at"`
}

type errorBody struct {
	Error string `json:"error"`
}

func TestCreateAndGetAccount(t *testing.T) {
	api := app.NewHandler()

	res := call(api, http.MethodPost, "/accounts", `{"owner":"Ana","initial_balance":10000}`)
	assertStatus(t, res, http.StatusCreated)
	want := accountBody{ID: "acc_1", Owner: "Ana", Balance: 10000}
	if got := decode[accountBody](t, res); got != want {
		t.Errorf("created = %+v, want %+v", got, want)
	}

	res = call(api, http.MethodGet, "/accounts/acc_1", "")
	assertStatus(t, res, http.StatusOK)
	if got := decode[accountBody](t, res); got != want {
		t.Errorf("fetched = %+v, want %+v", got, want)
	}
}

func TestTransferSucceeds(t *testing.T) {
	api := app.NewHandler()
	from := createAccount(t, api, "Ana", 10000)
	to := createAccount(t, api, "Luis", 0)

	before := time.Now().UTC().Truncate(time.Second)
	res := call(api, http.MethodPost, "/transfers",
		fmt.Sprintf(`{"from_account_id":%q,"to_account_id":%q,"amount":2500}`, from, to))

	assertStatus(t, res, http.StatusCreated)
	got := decode[transferBody](t, res)
	if got.ID != "trf_1" || got.FromAccountID != from || got.ToAccountID != to || got.Amount != 2500 {
		t.Errorf("transfer = %+v, want trf_1 moving 2500 from %s to %s", got, from, to)
	}
	createdAt, err := time.Parse(time.RFC3339, got.CreatedAt)
	if err != nil || !strings.HasSuffix(got.CreatedAt, "Z") {
		t.Errorf("created_at = %q, want an RFC 3339 UTC timestamp", got.CreatedAt)
	}
	if createdAt.Before(before) || createdAt.After(time.Now().UTC()) {
		t.Errorf("created_at = %s, want current time", got.CreatedAt)
	}

	assertBalance(t, api, from, 7500)
	assertBalance(t, api, to, 2500)
}

func TestTransferWithInsufficientFunds(t *testing.T) {
	api := app.NewHandler()
	from := createAccount(t, api, "Ana", 1000)
	to := createAccount(t, api, "Luis", 500)

	res := call(api, http.MethodPost, "/transfers",
		fmt.Sprintf(`{"from_account_id":%q,"to_account_id":%q,"amount":1001}`, from, to))

	assertStatus(t, res, http.StatusUnprocessableEntity)
	if body := decode[errorBody](t, res); body.Error == "" {
		t.Error("error message must not be empty")
	}
	assertBalance(t, api, from, 1000)
	assertBalance(t, api, to, 500)
}

// TestConcurrentTransfersPreserveTotalBalance fires many simultaneous
// transfers, including opposite directions over the same pair of accounts,
// and verifies that money is neither created nor destroyed, that no balance
// goes negative and that the service does not deadlock.
func TestConcurrentTransfersPreserveTotalBalance(t *testing.T) {
	const (
		numAccounts       = 5
		initialBalance    = 1000
		workers           = 40
		transfersByWorker = 100
	)

	api := app.NewHandler()
	ids := make([]string, numAccounts)
	for i := range ids {
		ids[i] = createAccount(t, api, fmt.Sprintf("owner-%d", i), initialBalance)
	}

	var (
		wg       sync.WaitGroup
		mu       sync.Mutex
		statuses = make(map[int]int)
	)
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range transfersByWorker {
				a := (w + i) % numAccounts
				b := (a + 1 + i%(numAccounts-1)) % numAccounts
				from, to := ids[a], ids[b]
				if w%2 == 1 { // half of the workers move money the other way
					from, to = to, from
				}
				amount := i%300 + 1 // large enough to hit insufficient funds often

				res := call(api, http.MethodPost, "/transfers",
					fmt.Sprintf(`{"from_account_id":%q,"to_account_id":%q,"amount":%d}`, from, to, amount))

				mu.Lock()
				statuses[res.Code]++
				mu.Unlock()
			}
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("concurrent transfers did not finish: possible deadlock")
	}

	for status, count := range statuses {
		if status != http.StatusCreated && status != http.StatusUnprocessableEntity {
			t.Errorf("got %d responses with unexpected status %d", count, status)
		}
	}
	if statuses[http.StatusCreated] == 0 {
		t.Error("expected at least one successful transfer")
	}

	var total int64
	for _, id := range ids {
		balance := getAccount(t, api, id).Balance
		if balance < 0 {
			t.Errorf("%s has negative balance %d", id, balance)
		}
		total += balance
	}
	if want := int64(numAccounts * initialBalance); total != want {
		t.Errorf("total balance = %d, want %d", total, want)
	}
}

func TestAPIErrors(t *testing.T) {
	api := app.NewHandler()
	from := createAccount(t, api, "Ana", 100)
	to := createAccount(t, api, "Luis", 0)

	transfer := func(from, to string, amount int64) string {
		return fmt.Sprintf(`{"from_account_id":%q,"to_account_id":%q,"amount":%d}`, from, to, amount)
	}

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{"account: malformed JSON", http.MethodPost, "/accounts", `{"owner":`, http.StatusBadRequest},
		{"account: wrong field type", http.MethodPost, "/accounts", `{"owner":"Ana","initial_balance":"10"}`, http.StatusBadRequest},
		{"account: empty owner", http.MethodPost, "/accounts", `{"owner":"","initial_balance":10}`, http.StatusBadRequest},
		{"account: blank owner", http.MethodPost, "/accounts", `{"owner":"   ","initial_balance":10}`, http.StatusBadRequest},
		{"account: negative initial balance", http.MethodPost, "/accounts", `{"owner":"Ana","initial_balance":-1}`, http.StatusBadRequest},
		{"account: not found", http.MethodGet, "/accounts/acc_404", "", http.StatusNotFound},
		{"transfer: malformed JSON", http.MethodPost, "/transfers", `not json`, http.StatusBadRequest},
		{"transfer: zero amount", http.MethodPost, "/transfers", transfer(from, to, 0), http.StatusBadRequest},
		{"transfer: negative amount", http.MethodPost, "/transfers", transfer(from, to, -10), http.StatusBadRequest},
		{"transfer: same account", http.MethodPost, "/transfers", transfer(from, from, 10), http.StatusBadRequest},
		{"transfer: invalid input wins over unknown account", http.MethodPost, "/transfers", transfer("acc_404", "acc_404", 10), http.StatusBadRequest},
		{"transfer: unknown source", http.MethodPost, "/transfers", transfer("acc_404", to, 10), http.StatusNotFound},
		{"transfer: unknown destination", http.MethodPost, "/transfers", transfer(from, "acc_404", 10), http.StatusNotFound},
		{"transfer: insufficient funds", http.MethodPost, "/transfers", transfer(from, to, 101), http.StatusUnprocessableEntity},
		{"unknown route", http.MethodGet, "/unknown", "", http.StatusNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := call(api, tt.method, tt.path, tt.body)

			assertStatus(t, res, tt.wantStatus)
			if body := decode[errorBody](t, res); body.Error == "" {
				t.Error("error message must not be empty")
			}
		})
	}

	// None of the failed requests may have moved money.
	assertBalance(t, api, from, 100)
	assertBalance(t, api, to, 0)
}

func call(api http.Handler, method, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	api.ServeHTTP(res, req)

	return res
}

func decode[T any](t *testing.T, res *httptest.ResponseRecorder) T {
	t.Helper()

	if ct := res.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var body T
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode response %T: %v", body, err)
	}

	return body
}

func assertStatus(t *testing.T, res *httptest.ResponseRecorder, want int) {
	t.Helper()

	if res.Code != want {
		t.Fatalf("status = %d, want %d (body: %s)", res.Code, want, res.Body.String())
	}
}

func createAccount(t *testing.T, api http.Handler, owner string, balance int64) string {
	t.Helper()

	res := call(api, http.MethodPost, "/accounts", fmt.Sprintf(`{"owner":%q,"initial_balance":%d}`, owner, balance))
	assertStatus(t, res, http.StatusCreated)

	return decode[accountBody](t, res).ID
}

func getAccount(t *testing.T, api http.Handler, id string) accountBody {
	t.Helper()

	res := call(api, http.MethodGet, "/accounts/"+id, "")
	assertStatus(t, res, http.StatusOK)

	return decode[accountBody](t, res)
}

func assertBalance(t *testing.T, api http.Handler, id string, want int64) {
	t.Helper()

	if got := getAccount(t, api, id).Balance; got != want {
		t.Errorf("%s balance = %d, want %d", id, got, want)
	}
}
