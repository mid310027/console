# go build -o agent.exe agent.go
go build -ldflags -H=windowsgui -o agent.exe agent.go
pause