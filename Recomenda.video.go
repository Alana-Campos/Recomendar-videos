package main

import (
	"fmt"
	"math/rand"
	"time"
)

func RecomendarVideo() int {

	rand.Seed(time.Now().UnixNano())
	proximoID := rand.Intn(1000) * 7
	return proximoID

}

func main2() {
	var logErro string
	var status string
	usuarioID := 123

	fmt.Println("Iniciando Sessão para Usuário:", usuarioID)

	status, logErro = "Ativo", "Nenhum erro até agora"
	fmt.Println("Status:", status, "| Log:", logErro)

	status = "Pausado"
	logErro = "Usuário ficou inativo"
	fmt.Println("Status atualizado:", status, "| Log atualizado:", logErro)

	videSugerido := RecomendarVideo()

	fmt.Printf("\n--- Relatório Final ---\n")
	fmt.Printf("Status Final: %s\n", status)
	fmt.Printf("Sugestão de Vídeo ID: %d\n", videSugerido)
	fmt.Printf("Último Log: %s\n", logErro)
}
