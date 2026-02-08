package main

import (
	"fmt"
	"net"
)

func handle_connection(fd net.Conn) {
	defer fd.Close();
	buff := make([]byte, 1024);

	for {
		n, err := fd.Read(buff);
		if err != nil {
			return;
		}
		fmt.Println(string(buff[:n-1]));

		fd.Write(buff[:n]);
	}
}

func main() {
	fd, _ := net.Listen("tcp", ":8080");

	for {
		client_fd, _ := fd.Accept();

		go handle_connection(client_fd);
	}

	fd.Close();
}
