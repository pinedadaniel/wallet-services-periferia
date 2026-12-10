# Wallet Service

Microservicio en Go para la gestión de cuentas y transferencias de una billetera digital.
Sin dependencias y almacenamiento en memoria.

## Ejecución

Requiere Go 1.22 o superior.

```bash
go run ./cmd/api
```

El servicio expone la API en el puerto `8080`:

| Método | Ruta              | Descripción                 |
|--------|-------------------|-----------------------------|
| POST   | `/accounts`       | Crea una cuenta             |
| GET    | `/accounts/{id}`  | Consulta una cuenta         |
| POST   | `/transfers`      | Transfiere entre cuentas    |

## Pruebas

```bash
go test -race ./...
```

> En Windows, el detector de carreras requiere CGO habilitado. Como alternativa, con Docker:
> `docker run --rm -v "$PWD":/src -w /src golang:1.22 go test -race ./...`

## Decisión técnica principal: concurrencia en las transferencias

El requisito crítico era garantizar que bajo muchas transferencias simultáneas, no se pierda
ni se cree dinero y que el servicio nunca se bloquee.

Descarté un mutex global porque aunque es correcto, serializa todas las operaciones, incluso
entre cuentas que no tienen relación. En su lugar, cada cuenta tiene su propio lock, lo que
permite procesar en paralelo transferencias independientes.

Esto introduce el riesgo de deadlock cuando dos transferencias opuestas (A→B y B→A) se ejecutan
al mismo tiempo. Lo evité adquiriendo los locks **siempre en orden ascendente de ID**, de modo
que ambas operaciones compiten en el mismo orden y no pueden bloquearse mutuamente.

Para garantizar la atomicidad, el débito y el crédito se aplican sobre copias de las cuentas y
solo se persisten si la operación completa es válida. Ante cualquier error, como fondos
insuficientes, ningún saldo se modifica.

La prueba de concurrencia ejecuta miles de transferencias cruzadas en paralelo y verifica que
el saldo total se conserve, que ninguna cuenta quede en negativo y que no haya bloqueos.

