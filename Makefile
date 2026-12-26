BINARY_NAME := jijabot
CMD_PATH    := ./cmd/jijabot
BIN_DIR     := bin
LDFLAGS     := -s -w
DIST_NAME   := jijabot_v1.x.x

.PHONY: all build build-linux build-windows clean package-windows

all: build

build: build-linux build-windows

build-linux:
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o ${BIN_DIR}/${BINARY_NAME} ${CMD_PATH}

build-windows:
	CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -ldflags="$(LDFLAGS)" -o ${BIN_DIR}/${BINARY_NAME}.exe ${CMD_PATH}

package-windows: build-windows
	rm -rf ${DIST_NAME} ${DIST_NAME}.zip
	mkdir -p ${DIST_NAME}/${BIN_DIR} ${DIST_NAME}/data ${DIST_NAME}/config
	cp config/config.yaml.example ${DIST_NAME}/config/config.yaml.example
	cp config/phrasebook.yaml.example ${DIST_NAME}/config/phrasebook.yaml.example
	cp ${BIN_DIR}/${BINARY_NAME}.exe ${DIST_NAME}/${BIN_DIR}/
	zip -r ${DIST_NAME}.zip ${DIST_NAME}

clean:
	rm -rf ${BIN_DIR} ${DIST_NAME} ${DIST_NAME}.zip
