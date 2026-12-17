package main

import (
	"encoding/json"
	"fmt"
	"goexpert-desafio-2/internal/brasilapi"
	"goexpert-desafio-2/internal/viacep"
	"net/http"
	"time"
)

type Endereco struct {
	Cep string `json:"cep"`
	Rua string `json:"rua"`
	API string `json:"api"`
}

func main() {
	http.HandleFunc("/", buscarEnderecoHandler)
	http.ListenAndServe(":8080", nil)
}

func buscarBrasilAPI(cep string, canal chan<- Endereco) {
	r, err := brasilapi.Buscar(cep)
	if err != nil {
		fmt.Sprintf("Error calling buscarBrasilAPI: %v", err)
		return
	}
	canal <- Endereco{
		Cep: r.Cep,
		Rua: r.Street,
		API: "BrasilAPI",
	}
}

func buscarViaCEP(cep string, canal chan<- Endereco) {
	r, err := viacep.Buscar(cep)
	if err != nil {
		fmt.Sprintf("Error calling buscarViaCEP: %v", err)
		return
	}
	canal <- Endereco{
		Cep: r.Cep,
		Rua: r.Logradouro,
		API: "ViaCEP",
	}
}

func buscarEnderecoHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	cep := r.URL.Query().Get("cep")
	if cep == "" {
		http.Error(w, "CEP is required", http.StatusBadRequest)
		return
	}

	canal := make(chan Endereco)
	go buscarViaCEP(cep, canal)
	go buscarBrasilAPI(cep, canal)

	select {
	case endereco := <-canal:
		json.NewEncoder(w).Encode(endereco)
		return
	case <-time.After(1 * time.Second):
		http.Error(w, "Timeout waiting for response", http.StatusGatewayTimeout)
		return
	} // fmt.Fprintf(w, "CEP: %s, Rua: %s, API: %s", endereco.Cep, endereco.Rua, endereco.API)
}
