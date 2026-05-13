#setup Go
```sh
export PATH=$HOME/go/bin:$PATH
```
```sh
goose -dir migrations postgres "postgres://postgres:password@localhost:5432/postgres?sslmode=disable" up
```
# access database

```sh
docker exec -it workoutDB psql -U postgres
```
