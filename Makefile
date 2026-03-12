TARGETBIN=authPassword
.PHONY:	all ${TARGETBIN}.exe ${TARGETBIN} ${TARGETBIN}-ARM64 ${TARGETBIN}-ARM

BUILD_ROOT=$(PWD)
all: ${TARGETBIN}
	@echo "所有平台编译完成。"

${TARGETBIN}:
	@gofmt -l -w ${BUILD_ROOT}/
	@export GO111MODULE=on && \
	export GOPROXY=https://goproxy.cn && \
	go build -ldflags "-w -s" -o $@ auth-passwd-linux.go
	@chmod 777 $@

${TARGETBIN}-ARM64:
	@gofmt -l -w ${BUILD_ROOT}/
	@echo "编译 ARM64 动态版本..."
	@export GO111MODULE=on && \
	export GOPROXY=https://goproxy.cn && \
	GOARCH=arm64 GOOS="linux" CGO_ENABLED=1 CC=aarch64-linux-gnu-gcc go build -ldflags "-w" -o $@ auth-passwd-linux.go
	@chmod 777 $@
	@echo "编译完成: $@"
	@file $@
${TARGETBIN}-ARM:
	@gofmt -l -w ${BUILD_ROOT}/
	@export GO111MODULE=on && \
	export GOPROXY=https://goproxy.io && \
	GOARCH=arm GOOS="linux" GOARM=7 CGO_ENABLED=1 CC=arm-linux-gnueabi-gcc go build -ldflags "-w -extldflags -static" -o $@ auth-passwd-linux.go
	@chmod 777 $@ 

install:
	@mkdir -p out
	@chmod 777 ${TARGETBIN}.exe  ${TARGETBIN}
	@cp -a conf ${TARGETBIN}.exe  ${TARGETBIN}  out/
	sync;sync
	@echo "[Done]"

.PHONY: clean  install
clean:
	@rm -rf ${TARGETBIN}.exe  ${TARGETBIN} ${TARGETBIN}-ARM64 ${TARGETBIN}-ARM *.log *.db *.zip
	@echo "[clean Done]"
