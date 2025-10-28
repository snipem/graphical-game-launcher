build:
	go build -o launcher
	cp launcher $(HOME)/bin/launcher 

install: build
	scp launcher rog:bin

run:
	go run . "testfiles/*" "ls -l -t"
