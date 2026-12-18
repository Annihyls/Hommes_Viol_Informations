# Hommes Viol Informations

## Requirement
- Golang 1.27.0 or newer
- Docker 29.8.2 or newer

## Set up

### Build
First you need to create a .env file that contains this variables :
```
# ----- Database user definition ------#
export USER_POSTGRES_LOGIN=""
export USER_POSTGRES_PASSWORD=""

export USER_INTERNAL_LOGIN=""
export USER_INTERNAL_PASSWORD=""
 
export USER_EXTERNAL_LOGIN=""
export USER_EXTERNAL_PASSWORD=""
 
export HVI_SERVER_CONF=""
export SECRETE_KEY_SHA512=""
# ------------------------------------#
```
You replace "" by your wanted configuration.

Then you can execute export_env.sh
```
./export_env.sh
```

If it a success, you can execute setup_database.sh
```
./setup_database.sh
```

If it also a success, execute the following command to start the server:
```
cd hvi_server/
./start_server.sh
```

And if you want running tests:
```
./start_server.sh test
```
