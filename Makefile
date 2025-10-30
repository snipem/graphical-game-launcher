build:
	go build -o launcher
	cp launcher $(HOME)/bin/launcher 

install: build
	scp launcher 192.168.178.86:bin

run:
	go run . "testfiles/*" "ls -l -t"
