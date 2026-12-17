package brasilapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type IBGE struct {
	City  string `json:"city"`
	State string `json:"state"`
}

type BrasilAPI struct {
	Cep          string `json:"cep"`
	State        string `json:"state"`
	City         string `json:"city"`
	Neighborhood string `json:"neighborhood"`
	Street       string `json:"street"`
	Service      string `json:"service"`
	IBGE         IBGE   `json:"ibge"`
}

func Buscar(cep string) (response *BrasilAPI, err error) {
	urlBuscaCep := fmt.Sprintf("https://brasilapi.com.br/api/cep/v1/%v", cep)
	req, err := http.Get(urlBuscaCep)
	if err != nil {
		return nil, err
	}
	defer req.Body.Close()
	res, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	var data BrasilAPI
	err = json.Unmarshal(res, &data)
	if err != nil {
		return nil, err
	}
	return &data, nil
}
