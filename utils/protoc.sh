export GO_PATH=~/go
export PATH=$PATH:/$GO_PATH/bin

protoc --go_out=./pkg/proto/ --go-grpc_out=./pkg/proto/ ./pkg/proto/$1/$1.proto