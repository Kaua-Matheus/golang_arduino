package service

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func Client(){
	conn, err := net.Dial("tcp", "localhost:8080");
	if err != nil {
		panic(err);
	}
	defer conn.Close();

	fmt.Println("Conectando ao servidor, digite uma mensagem: ");
	reader := bufio.NewReader(os.Stdin);

	for {
		fmt.Println(">");
		msg, _ := reader.ReadString('\n');

		// Função de Conn para "escrever" uma mensagem
		conn.Write([]byte(msg));

		response := make([]byte, 1024);
		n, _ := conn.Read(response);
		fmt.Println("Resposta: ", string(response[:n]))
	}
}