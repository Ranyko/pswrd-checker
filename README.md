# 🔐 Pswrd Checker - Verificador de Força e Vazamento de Senhas

Um utilitário de linha de comando (CLI) construído em **Go** focado em alta performance. Ele avalia a força de senhas por meio de regras de complexidade locais e consulta a API do [Have I Been Pwned](https://haveibeenpwned.com/) para checar se as senhas já foram expostas em vazamentos de dados reais.

Tudo isso utilizando o poder da **Concorrência do Go** (Goroutines e Channels) para processar milhares de senhas em segundos.

---

## ✨ Funcionalidades

- **🔒 Validação Local de Força**: Verifica tamanho, letras maiúsculas/minúsculas, números e caracteres especiais.
- **🌐 Checagem de Vazamento**: Integração com a API do *Have I Been Pwned*.
- **🛡️ Privacidade Garantida**: Utiliza o modelo *k-Anonymity*. Apenas os 5 primeiros caracteres do hash SHA-1 da sua senha saem da sua máquina. Sua senha real **nunca** é enviada pela rede.
- **⚡ Alta Performance**: Utiliza um *Worker Pool* com goroutines para checar múltiplas senhas simultaneamente.
- **🚦 Controle de Rate Limit**: Respeita limites de requisições da API de forma inteligente com "exponential backoff".
- **🎨 Saída Formatada**: Exibição de relatórios coloridos e alinhados em tabela diretamente no terminal.

---

## 🛠️ Como Funciona a Arquitetura?

### O Worker Pool
Para evitar o estrangulamento da rede e banimentos por *Rate Limit* da API (Erro HTTP 429), o sistema instacia um número fixo de **Workers** (goroutines). Eles operam lendo de um canal de tarefas (`jobs`), processam as senhas em paralelo e jogam os relatórios num canal de saída (`results`), que é consolidado pela Thread principal.

### O Modelo k-Anonymity
Para checar se sua senha vazou sem precisar revelá-la:
1. O CLI transforma sua senha num Hash SHA-1.
2. Ele recorta e envia **apenas os 5 primeiros caracteres** desse hash para a API.
3. A API devolve milhares de sufixos de hashes vazados que começam com aqueles 5 caracteres.
4. O programa procura o resto do hash da sua senha no meio desse retorno de forma 100% local.

---

## 🚀 Como Usar

Você pode testar uma única senha rápida, ou passar um arquivo de texto lotado de senhas (uma senha por linha) para um teste em lote.

### Rodando com o código fonte (Requer Go instalado)
```bash
# Verificar apenas uma senha:
go run main.go -password "MinhaSenhaSuperSecreta123!"

# Verificar milhares de senhas a partir de um arquivo de texto:
go run main.go -file senhas_teste.txt
```

### Usando o Executável (Não requer nada instalado)
Se você tem os binários já compilados, basta rodar diretamente no terminal do seu sistema operacional:

**No Windows:**
```powershell
.\pswrd_checker.exe -file senhas_teste.txt
```

**No Linux/Mac:**
```bash
./pswrd_checker_linux -file senhas_teste.txt
```

---

## 📦 Como Compilar (Gerar Executáveis)

Graças ao *Cross-Compilation* nativo do Go, você pode gerar os executáveis para todos os sistemas operacionais a partir da sua máquina:

```powershell
# Para Windows
$env:GOOS="windows"; $env:GOARCH="amd64"; go build -o pswrd_checker.exe main.go

# Para Linux
$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o pswrd_checker_linux main.go

# Para macOS (Processadores Apple Silicon M1/M2)
$env:GOOS="darwin"; $env:GOARCH="arm64"; go build -o pswrd_checker_mac main.go
```

---

## 🔮 Próximos passos

Este projeto cumpriu seu objetivo de estudar concorrência em Go, consumo de APIs e desenvolvimento de CLIs.

Melhorias que pretendo implementar nas próximas versões ou aplicar nos próximos projetos:

- Organizar o código em múltiplos arquivos e pacotes para melhorar a separação de responsabilidades.
- Tornar a arquitetura mais modular, facilitando manutenção e testes.
- Adicionar testes unitários para as validações de senha.
- Permitir configurar a quantidade de workers pela linha de comando.
- Melhorar o tratamento de logs e erros.

## 🎓 O que aprendi

Durante este projeto pratiquei:

- Goroutines
- Channels
- Worker Pools
- WaitGroups
- Consumo de APIs HTTP
- Geração de hashes SHA-1
- Leitura de arquivos
- Tratamento de erros em Go

---
*Desenvolvido para estudo e livre para uso. *
