package copytext

import "testing"

func TestFinalMessage(t *testing.T) {
	const want = "Pronto! Reinicie o computador e aperte F12 (ou a tecla de boot do seu PC) para iniciar o YAMI OS."
	if FinalMessage != want {
		t.Fatalf("mensagem final = %q", FinalMessage)
	}
	if ConfirmPhrase != "APAGAR" {
		t.Fatalf("frase = %q", ConfirmPhrase)
	}
}
