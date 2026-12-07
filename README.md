# 🚀 Pós Go Expert — Desafio 02: Multithreading

> Sistema em Go que consulta duas APIs de CEP em paralelo e retorna a resposta mais rápida, usando Goroutines, Channels e Select.

## 📋 Sobre o Desafio

Neste desafio, você deve aplicar conhecimentos de Multithreading e APIs para construir um sistema que busca o endereço mais rápido entre duas APIs distintas. O foco é lidar com requisições simultâneas, tratamento de concorrência e timeouts.

## 🎯 APIs Alvo

| API | Endpoint |
|---|---|
| BrasilAPI | `https://brasilapi.com.br/api/cep/v1/{cep}` |
| ViaCEP | `http://viacep.com.br/ws/{cep}/json/` |

## ⚙️ Requisitos Técnicos

- [ ] **Requisições simultâneas**: o sistema deve fazer a requisição para as duas APIs ao mesmo tempo (em paralelo)
- [ ] **Race condition**: aceitar apenas a resposta da API que responder mais rápido e descartar a resposta da mais lenta
- [ ] **Output**: exibir no terminal os dados do endereço recebido e qual API entregou a resposta (BrasilAPI ou ViaCEP)
- [ ] **Timeout**: limite de resposta de 1 segundo — caso nenhuma das APIs responda dentro desse tempo, exibir um erro de timeout

## 🛠️ Tecnologias

- **Linguagem**: Go (Golang)
- **Conceitos**: Goroutines, Channels, Select, package `net/http`

## 📦 Entregável

- **Link do Repositório**: link para o repositório no GitHub contendo o código-fonte
- **README**: instruções de como rodar o projeto

## 📐 Regras de Entrega

- **Repositório Único**: é obrigatória a entrega de apenas um projeto por repositório
- **Branch Principal**: todo o código deve estar na branch `main`
- **Documentação**: o README deve explicar claramente como executar e testar a aplicação
