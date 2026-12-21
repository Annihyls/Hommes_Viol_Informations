#!/bin/sh
cd src
if [ "$1" = "test" ]; then
    unset USER_POSTGRES_LOGIN
    unset USER_POSTGRES_PASSWORD
    unset USER_INTERNAL_LOGIN
    unset USER_INTERNAL_PASSWORD
    unset USER_EXTERNAL_LOGIN
    unset USER_EXTERNAL_PASSWORD
    unset HVI_SERVER_CONF
    unset SECRETE_KEY_TOKENS
    unset SECRETE_KEY_PASSWORDS
    mkdir -p ../coverage-report
    go test -tags debug -v -coverprofile=../coverage-report/coverage.out ./...
    go tool cover -html=../coverage-report/coverage.out \
       -o ../coverage-report/coverage.html
elif [ "$1" = "debug" ]; then
        . ../../.env
        go run -tags debug main.go
else
	 . ../../.env
        go run main.go
fi
cd ../
