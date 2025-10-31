.PHONY: testfiles

build:
	go build -o launcher
	cp launcher $(HOME)/bin/launcher 

deps:
	# For Fedora
	dnf install mesa-libGL-devel libXi-devel libXcursor-devel libXrandr-devel libXinerama-devel wayland-devel libxkbcommon-devel

testfiles:
	for i in {1..100}; do touch testfiles/testfile_$i.vpx; done

install: build
	scp launcher 192.168.178.86:bin

run:
	go run . "testfiles/*" "ls -l -t"
