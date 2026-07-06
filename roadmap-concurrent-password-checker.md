# Roadmap: Concurrent Password & Breach Checker

## Visão Geral
Utilitário de linha de comando (CLI) em Go que avalia a força de senhas por meio de regras complexas e consulta a API externa do *Have I Been Pwned* para checar vazamentos reais, utilizando concorrência para alta performance.

## Fase 1: Fundamentos (Semanas 1-2)
- [x] Configurar ambiente Go e criar estrutura inicial do projeto CLI.
- [x] Implementar leitura de senhas via argumentos de linha de comando (CLI flags).
- [x] Criar funções de validação local de força de senha (tamanho, caracteres especiais, maiúsculas/minúsculas, números).
- [x] Escrever testes unitários básicos para as funções de validação local.

## Fase 2: Integração com API (Semana 3)
- [x] Estudar a documentação da API *Have I Been Pwned* (k-Anonymity model).
- [x] Implementar a lógica de hash SHA-1 da senha.
- [x] Fazer requisição HTTP para a API passando os primeiros 5 caracteres do hash.
- [x] Processar a resposta e verificar se o sufixo do hash está na lista de vazamentos.
- [x] Tratar erros de requisição e rate limits.

## Fase 3: Concorrência e Alta Performance (Semanas 4-5)
- [x] Refatorar o código para suportar a verificação de um arquivo contendo milhares de senhas.
- [x] Implementar *Goroutines* para disparar múltiplas verificações simultaneamente.
- [x] Utilizar *Channels* para coletar e consolidar os resultados (seguras, fracas, vazadas).
- [x] Implementar um mecanismo de *Worker Pool* para controlar o limite de concorrência e evitar sobrecarga na API ou na rede local.

## Fase 4: Acabamento e Documentação (Semana 6)
- [x] Melhorar a formatação da saída no terminal (cores, tabelas, progresso).
- [x] Compilar o binário para diferentes sistemas operacionais (Windows, Linux, macOS).
- [x] Escrever o README.md detalhado com instruções de uso, exemplos e explicação da arquitetura concorrente.
- [ ] Publicar no GitHub.
