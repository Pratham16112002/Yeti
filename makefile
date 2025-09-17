APP_NAME=logger-demo
CMD_DIR=./cmd/demo
BIN_DIR=./bin

.PHONY: all run test clean

run:
	go run ${CMD_DIR}

clean:
	rm -rf ${BIN_DIR}