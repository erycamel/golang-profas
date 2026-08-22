# golang-profas

## Install MariaDB and create database `profas`
```bash
docker pull mariadb:11.4
docker run --name profas-mariadb -p 3306:3306 -e MYSQL_ROOT_PASSWORD=password -d mariadb:11.4
docker exec -i profas-mariadb mariadb -uroot -ppassword <<< "CREATE DATABASE profas;"
```

## Migrate Up
```bash
docker run -it --rm --network host --volume ./db:/db migrate/migrate:latest -path=/db/migrations -database "mysql://root:password@tcp(localhost:3306)/profas" up
```

## Migrate Down
```bash
docker run -it --rm --network host --volume ./db:/db migrate/migrate:latest -path=/db/migrations -database "mysql://root:password@tcp(localhost:3306)/profas" down
```

```bash
```