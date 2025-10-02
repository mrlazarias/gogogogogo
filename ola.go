package main

import "fmt" // Pacote que contém a função Println

func Ola(nome string) string {
	return "Olá, " + nome
} // Lembrar de definir o tipo de retorno

func main() {
	fmt.Println(Ola("mundo"))
}
