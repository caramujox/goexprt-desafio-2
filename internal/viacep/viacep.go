package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type ViaCEP struct {
	Cep         string `json:"cep"`
	Logradouro  string `json:"logradouro"`
	Complemento string `json:"complemento"`
	Unidade     string `json:"unidade"`
	Bairro      string `json:"bairro"`
	Localidade  string `json:"localidade"`
	Uf          string `json:"uf"`
	Estado      string `json:"estado"`
	Regiao      string `json:"regiao"`
	Ibge        string `json:"ibge"`
	Gia         string `json:"gia"`
	Ddd         string `json:"ddd"`
	Siafi       string `json:"siafi"`
}

func main() {
	for _, url := range os.Args[1:] {
		urlBuscaCep := fmt.Sprintf("https://viacep.com.br/ws/%v/json/", url)
		req, err := http.Get(urlBuscaCep)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao fazer minha requisição: %v\n", err)
		}

		defer req.Body.Close()
		res, err := io.ReadAll(req.Body)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao ler a resposta %v\n", err)
		}

		var data ViaCEP
		err = json.Unmarshal(res, &data)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao fazer o parse da resposta: %v\n", err)
		}
		fmt.Println(data)

		file, err := os.Create("infoCEP.txt")
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erro ao criar Arquivo: %v\n", err)
		}
		defer file.Close()
		_, err = file.WriteString(fmt.Sprintf("CEP: %s, Logradouro: %s, Complemento: %s, Bairro: %s, Localidade: %s, UF: %s\n",
			data.Cep, data.Logradouro, data.Complemento, data.Bairro, data.Localidade, data.Uf))

		fmt.Println("Arquivo criado com sucesso")
		fmt.Println("Cidade: ", data.Localidade)

	}
}
