package main

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorCyan   = "\033[36m"
)

// CheckResult armazena o resultado consolidado da análise de uma única senha.
// Esse struct é trafegado através dos canais entre os workers e a função principal.
type CheckResult struct {
	Password string
	IsStrong bool
	Problems []string
	IsPwned  bool
	Error    error
}

// main é o ponto de entrada do CLI. Ele cuida de fazer o parse dos argumentos,
// inicializar as goroutines (Worker Pool) e consolidar os relatórios exibidos na tela.
func main() {
	password := flag.String("password", "", "Senha a ser verificada")
	file := flag.String("file", "", "Arquivo de senhas (.txt) para testar em lote")
	flag.Parse()

	var pswrdToCheck []string

	if *password != "" {
		pswrdToCheck = append(pswrdToCheck, *password)
	}
	if *file != "" {
		f, err := os.Open(*file)
		if err != nil {
			fmt.Printf("Erro ao abrir arquivo: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()

		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			linha := strings.TrimSpace(scanner.Text())
			if linha != "" {
				pswrdToCheck = append(pswrdToCheck, linha)
			}
		}
		if err := scanner.Err(); err != nil {
			fmt.Printf("Erro ao ler arquivo: %v\n", err)
			os.Exit(1)
		}
	}

	if *password == "" && *file == "" {
		fmt.Println("Erro: Você precisa fornecer uma senha usando a flag -password ou um arquivo usando a flag -file")
		os.Exit(1)
	}

	totalSenhas := len(pswrdToCheck)

	jobs := make(chan string, totalSenhas)

	results := make(chan CheckResult, totalSenhas)

	var wg sync.WaitGroup

	for i:= 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}
	

	for _, pswrd := range pswrdToCheck {
		jobs <- pswrd
	}
	close(jobs)

	go func(){
		wg.Wait()
		close(results)
	}()


	var seguras, fracas, vazadas, erros int

	fmt.Println("\n" + ColorCyan + "=====================================================================================" + ColorReset)
	fmt.Printf("%-25s | %-10s | %-10s | %s\n", "SENHA", "FORTE?", "VAZOU?", "DETALHES")
	fmt.Println(ColorCyan + "=====================================================================================" + ColorReset)

	for res := range results {
		// Vamos encurtar a senha se ela for muito gigante pra não quebrar a tabela
		senhaPrint := res.Password
		if len(senhaPrint) > 22 {
			senhaPrint = senhaPrint[:22] + "..."
		}

		if res.Error != nil {
			erros++
			// \t é a tecla TAB, ajuda a dar espaçamento
			fmt.Printf("%-25s | %-10s | %-10s | %sERRO: %v%s\n\n", senhaPrint, "-", "-", ColorYellow, res.Error, ColorReset)
			continue
		}

		// Definindo as cores baseados no status
		statusVazada := ColorGreen + "Não" + ColorReset
		if res.IsPwned {
			statusVazada = ColorRed + "SIM" + ColorReset
			vazadas++
		}

		statusForte := ColorGreen + "Sim" + ColorReset
		detalhes := ""
		if !res.IsStrong {
			statusForte = ColorRed + "Não" + ColorReset
			detalhes = strings.Join(res.Problems, ", ")
			fracas++
		} else {
			seguras++
		}

		// Imprimindo a linha da tabela perfeitamente alinhada!
		// Note que na tabela, usamos %-25s (25 espaços pra senha), %-19s (espaço para o status com os caracteres invisíveis da cor)
		fmt.Printf("%-25s | %-19s | %-19s | %s\n\n", senhaPrint, statusForte, statusVazada, detalhes)
	}

	fmt.Println("\n" + ColorCyan + "==================================" + ColorReset)
	fmt.Println(ColorCyan + "       RESUMO DA VERIFICAÇÃO      " + ColorReset)
	fmt.Println(ColorCyan + "==================================" + ColorReset)
	fmt.Printf("Total analisado : %d\n", totalSenhas)
	fmt.Printf("Senhas seguras  : %s%d%s\n", ColorGreen, seguras, ColorReset)
	fmt.Printf("Senhas fracas   : %s%d%s\n", ColorRed, fracas, ColorReset)
	fmt.Printf("Senhas vazadas  : %s%d%s\n", ColorRed, vazadas, ColorReset)
	if erros > 0 {
		fmt.Printf("Erros de rede   : %s%d%s\n", ColorYellow, erros, ColorReset)
	}
	fmt.Println(ColorCyan + "==================================" + ColorReset)
	
}


// checkPasswordStrength avalia a força da senha baseando-se em quatro critérios locais:
// 1. Tamanho mínimo (8 caracteres)
// 2. Presença de letra maiúscula
// 3. Presença de letra minúscula
// 4. Presença de números
// 5. Presença de caracteres especiais
// Retorna um booleano indicando se é forte, e uma lista com os problemas encontrados.
func checkPasswordStrength(password string) (bool, []string) {
	var problemas []string
	if len(password) < 8 {
		problemas = append(problemas, "A senha deve ter pelo menos 8 caracteres")
	}

	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false

	for _, char := range password {
		if unicode.IsUpper(char) {
			hasUpper = true
		}
		if unicode.IsLower(char) {
			hasLower = true
		}
		if unicode.IsNumber(char) {
			hasNumber = true
		}
		if unicode.IsSymbol(char) || unicode.IsPunct(char) {
			hasSpecial = true
		}

	}

	if !hasUpper {
		problemas = append(problemas, "A senha deve conter uma letra maiúscula")
	}
	if !hasLower {
		problemas = append(problemas, "A senha deve conter uma letra minúscula")
	}
	if !hasNumber {
		problemas = append(problemas, "A senha deve conter um número")
	}
	if !hasSpecial {
		problemas = append(problemas, "A senha deve conter um caractere especial")
	}

	isStrong := len(problemas) == 0

	return isStrong, problemas
}

// generateSHA1 recebe uma string e retorna o seu respectivo hash criptográfico SHA-1
// formatado em letras maiúsculas. Esse hash é necessário para a API do Have I Been Pwned.
func generateSHA1(password string) string {
	hasher := sha1.New()

	hasher.Write([]byte(password))

	hashBytes := hasher.Sum(nil)
	hashString := hex.EncodeToString(hashBytes)

	return strings.ToUpper(hashString)
}

// checkPwned consulta a API k-Anonymity do Have I Been Pwned para verificar vazamentos.
// O modelo k-Anonymity envia apenas os 5 primeiros caracteres do hash (prefixo),
// garantindo que a senha completa (ou seu hash completo) nunca saia da máquina do usuário.
// Retorna true se a senha foi encontrada em vazamentos, false caso contrário, além de tratar Rate Limits (HTTP 429).
func checkPwned(hash string) (bool, error) {
	prefix := hash[:5]
	suffix := hash[5:]

	url := "https://api.pwnedpasswords.com/range/" + prefix

	var resp *http.Response
	var err error
	maxRetries := 3

	for i := 0; i < maxRetries; i++ {
		resp, err = http.Get(url)
		if err != nil {
			time.Sleep(time.Duration(i+1) * time.Second)
			continue
		}

		if resp.StatusCode == 200 {
			break
		}

		if resp.StatusCode == 429 {
			retryAfterStr := resp.Header.Get("Retry-After")
			sleepTime := time.Duration(i+1) * time.Second

			if retryAfterStr != "" {
				if segundos, errConv := strconv.Atoi(retryAfterStr); errConv == nil {
					sleepTime = time.Duration(segundos) * time.Second
				}
			}

			resp.Body.Close()
			time.Sleep(sleepTime)
			continue
		}

		resp.Body.Close()
		return false, fmt.Errorf("Erro na api. Código retornado: %d", resp.StatusCode)
	}

	if err != nil {
		return false, fmt.Errorf("falha ao conectar após %d tentativas: %v", maxRetries, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return false, fmt.Errorf("muitas requisições ou erro persistente. Código: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return false, err
	}

	linhas := strings.Split(string(body), "\n")
	for _, linha := range linhas {
		linha = strings.TrimSpace(linha)

		if strings.HasPrefix(linha, suffix) {
			return true, nil
		}
	}

	return false, nil
}


// worker é a função executada pelas goroutines simultaneamente (Worker Pool).
// Ele escuta senhas através do canal 'jobs', processa validações locais e na API,
// e despacha o 'CheckResult' no canal 'results'. 
// O wg.Done() é chamado ao término para sinalizar a conclusão da tarefa.
func worker(id int, jobs <-chan string, results chan<- CheckResult, wg *sync.WaitGroup){
	defer wg.Done()

	for password := range jobs {
		isStrong, problems := checkPasswordStrength(password)
		isPwned, err := checkPwned(generateSHA1(password))
		results <- CheckResult{
			Password: password,
			IsStrong: isStrong,
			Problems: problems,
			IsPwned:  isPwned,
			Error:    err,
		}
	}
}

