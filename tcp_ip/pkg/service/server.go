package service

import (
	"fmt"
	"net"
	"bufio"
	"strings"
)

func Server() {

	// Cria um servidor
	listener, err := net.Listen("tcp", ":8080");
	if err != nil {
		panic(err);
	}

	// Em qualquer caso, executa o Close que fecha o servidor
	defer listener.Close();
	fmt.Println("Servidor TCP ouvindo a porta 8080");

	for {
		conn, err := listener.Accept();
		if err != nil {
			fmt.Println("Erro na conexão: ", err);
			continue;
		}
		go handleConnection(conn);
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close();
	reader := bufio.NewReader(conn);

	// RemoteAddr mostra o ip do client
	fmt.Println("Nova conexão de: ", conn.RemoteAddr());

	for {
		message, err := reader.ReadString('\n'); if err != nil {
			fmt.Println("Cliente desconectado.");
			return;
		}

		message = strings.TrimSpace(message);
		fmt.Println("Comando recebido: ", message);

		if strings.HasPrefix(message, "GET") {
			handleGet(conn, message);
		} else {
			conn.Write([]byte("ERRO: comando desconhecido\n"));
		}
	}
}

func handleGet(conn net.Conn, msg string) {
	switch msg {
	case "GET /sensor/tmp":
		conn.Write([]byte("Ok 23.5\n"));

	default:
		conn.Write([]byte("NOT FOUND\n"));
	}
}