package confirm

import "testing"

func TestAccepted(t *testing.T) {
	if Accepted(true, "APAGAR") != true {
		t.Fatal("frase e caixa deveriam liberar")
	}
	if Accepted(true, " apagar ") {
		t.Fatal("a frase distingue maiúsculas")
	}
	if Accepted(true, " APAGAR ") != true {
		t.Fatal("espaço nas pontas pode ser ignorado")
	}
	if Accepted(false, "APAGAR") {
		t.Fatal("sem a caixa não libera")
	}
	if Accepted(true, "") || Accepted(false, "") {
		t.Fatal("vazio não libera")
	}
}
