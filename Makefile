# Сборка и проверки ClipSave. Тег purego включает Go-бэкенд gohook без cgo.

TAGS := purego

ifeq ($(OS),Windows_NT)
BINARY  := ClipSave.exe
LDFLAGS := -H windowsgui -s -w
else
BINARY  := ClipSave
LDFLAGS := -s -w
endif

# Go не может заменить образ запущенного бинарника и оставляет временную копию
# BINARY~; её тоже убирает clean.
BACKUP := $(BINARY)~

.PHONY: build icon run test vet clean

# Ресурсы с иконкой exe-файла (.syso) уже лежат в cmd/; цель нужна после
# изменения assets/icon.ico.
icon:
	go run github.com/akavel/rsrc@latest -arch amd64 -ico assets/icon.ico -o cmd/rsrc_windows_amd64.syso
	go run github.com/akavel/rsrc@latest -arch arm64 -ico assets/icon.ico -o cmd/rsrc_windows_arm64.syso

build:
	go build -tags $(TAGS) -ldflags "$(LDFLAGS)" -o $(BINARY) ./cmd

run:
	go run -tags $(TAGS) ./cmd

test:
	go test -tags $(TAGS) ./...

vet:
	go vet -tags $(TAGS) ./...

clean:
	rm -f $(BINARY) $(BACKUP)
