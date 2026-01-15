build:
	rm ./pack/pack.exe -f
	go build -o pack/pack.exe ./
	./pack/pack.exe -c config.test.conf
