package viacep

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

func Buscar(cep string) (response *ViaCEP, err error) {
	urlBuscaCep := fmt.Sprintf("https://viacep.com.br/ws/%v/json/", cep)
	req, err := http.Get(urlBuscaCep)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao fazer minha requisição: %v\n", err)
		return nil, err
	}

	defer req.Body.Close()
	res, err := io.ReadAll(req.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao ler a resposta %v\n", err)
		return nil, err
	}

	var data ViaCEP
	err = json.Unmarshal(res, &data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erro ao fazer o parse da resposta: %v\n", err)
		return nil, err
	}
	// fmt.Println(data)

	return &data, nil
}
