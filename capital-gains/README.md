# Code Challenge: Capital Gains

### Decisões tecnicas e Arquiteturais:
#### Linguagem
Embora tenha conhecimentos em Java e Kotlin, optei pelo Golang, por alguns motivos, dentre eles, pratica, por ser a linguagem que utilizo atualmente, simplicidade, por ser uma linguagem que praticamente não necessito importar pacotes, pois a grande maioria das funcionalidades é nativa, e praticidade por não ser uma linguagem que necessite de uma VM como as outras citadas anteriormente, gerando um executável compativel com o sistema operacional do usuário.

#### Arquitetura
Optei por utilizar uma arquitetura limpa, onde as regras de negocio ficam no dominio da aplicação, no projeto, a grande maioria das regras ficam no serviço de dominio (internal/domain/stocks/operation.go). Para realizar a leitura do arquivo e escrita da resposta, desenvolvi adaptadores no pacote files (internal/infra/files). 
 

#### Bibliotecas
Embora a linguagem tenha o recurso de entrada de parametros, via comando CLI, utilizei a biblioteca COBRA (github.com/spf13/cobra) amplamente utilizada pela comunidade, e que oferece recursos adicionais como, por exemplo, commando help da aplicação, além de simplificar o desenvolvimento.

### Instalação
Para a instação do Golang recomendo seguir o tutorial oficial da linguagem: https://go.dev/doc/install

### Compilação
Com o Golang devidamente instalado, você pode compilar a aplicação de duas formas:

#### Makefile
Para se gerar o executável, via make, execute o seguinte comando:
```
make build-cli
```

#### Golang
Para se gerar o executável, diretamente pela linguagem, execute o seguinte comando:
```
go build -o capital-gains
```

#### Docker
Deixei configurado para se gerar uma imagem da aplicação, porém não testei o funcionamento da mesma. Normalmente utilizo docker para rodar rest api, sendo essa a minha primeira experiencia gerando para CLI. Caso tenha experiencia com esse tipo de execução, utilize o comando para gerar a imagem:

```
make build-image
```

### Execução

Para se executar o processamento dos arquivos, use o comando:

```
./capital-gains --file <path_file>
```
##### Exemplos
Deixei uma pasta com todos os cenarios utilizados no desafio (scripts) e alguns adicionais. Caso queira utiliza-los. 

```
./capital-gains -f scripts/case01_02.txt
```

##### Ajuda: ./capital-gains -h
```
process entries stocks

Usage:
  capital-gains [flags]

Flags:
  -f, --file string   json file
  -h, --help          help for capital-gains
```

### Notas:
* Design Pattern: Para as ações de compra (buy) e venda (sell), utilizei o pattern "strategy", o que simplificou significativamente a solução. 

* Realizei testes unitários na aplicação, porém sem toda a cobertura do código, me concentrei apenas no dominio, que está todas as regras da aplicação. Caso queira executa-lo:
```
make test
```

