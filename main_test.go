package main

import (
	"testing"
)

func TestCheckPasswordStrength(t *testing.T) {
	// Teste 1: Senha Fraca (só letras minúsculas e curta)
	senhaFraca := "senha1"
	resultado, _ := checkPasswordStrength(senhaFraca)
	
	// Se a senha é fraca, o resultado ESPERADO é false.
	// Se retornar true, o nosso código falhou no teste!
	if resultado == true {
		t.Errorf("A senha '%s' é fraca, mas a função retornou que é forte (true)", senhaFraca)
	}

	// Teste 2: Senha Forte

	senhaForte := "Senh@F0rTec@!123"
	resultado, _ = checkPasswordStrength(senhaForte)
	if resultado == false {
		t.Errorf("A senha '%s' é forte, mas a função retornou que é fraca (false)", senhaForte)
	}
}
