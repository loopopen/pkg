.PHONY: proto

proto:
	@protoc --plugin=protoc-gen-go=$(GOPATH)/bin/protoc-gen-go \
	    --proto_path=. \
		--go_out=. \
		--go_opt=paths=source_relative \
		errorx/*.proto