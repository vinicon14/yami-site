package diskfilter

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// ExtraWait é a espera da segunda tela antes de aceitar a frase.
const ExtraWait = 5 * time.Second

// Selection é o disco que a pessoa escolheu, gravado no pedido elevado.
type Selection struct {
	Number    int
	Model     string
	Serial    string
	Signature string
	SizeBytes uint64
}

// AllowWrite é a revalidação do processo elevado. ioctlBytes 0 pula a
// comparação com o tamanho lido do dispositivo.
func AllowWrite(live Facts, sel Selection, ioctlBytes uint64) error {
	if live.blocked() {
		return fmt.Errorf("o disco %d é o disco do Windows, de boot ou tem um volume do Windows. Nada foi apagado", live.Number)
	}
	if live.Number != sel.Number {
		return fmt.Errorf("o número do disco mudou. Nada foi apagado")
	}
	if !sameText(live.Model, sel.Model) {
		return fmt.Errorf("o modelo do disco mudou (%s). Nada foi apagado", live.Model)
	}
	if !sameSerial(live.Serial, sel.Serial) {
		return fmt.Errorf("o número de série do disco mudou. Troque de volta o pendrive escolhido. Nada foi apagado")
	}
	if live.SizeBytes != sel.SizeBytes {
		return fmt.Errorf("o tamanho do disco mudou. Nada foi apagado")
	}
	if ioctlBytes > 0 && !closeEnough(ioctlBytes, sel.SizeBytes) {
		return fmt.Errorf("o tamanho lido no disco não é o da escolha. Nada foi apagado")
	}
	if IsInternal(live) {
		return fmt.Errorf("disco interno não pode ser gravado. Nada foi apagado")
	}
	if !IsFlash(live) && !IsExternalDrive(live) {
		return fmt.Errorf("este disco não é pendrive nem HD externo liberado. Nada foi apagado")
	}
	if normSerial(live.Serial) == "" && normSerial(sel.Serial) == "" {
		if !IsFlash(live) || live.SizeBytes > LargeDisk {
			return fmt.Errorf("disco sem número de série só é aceito se for pendrive de até 128 GiB. Nada foi apagado")
		}
		if !signaturesMatch(live.Signature, sel.Signature) {
			return fmt.Errorf("a assinatura do disco não pôde ser lida ou não confere. Nada foi apagado")
		}
	}
	return nil
}

// Authorize não lê extraConfirmed de lugar nenhum. promptAccepted só é
// verdadeiro depois que este processo mostrou a frase e a contagem.
func Authorize(live Facts, sel Selection, ioctlBytes uint64, promptAccepted bool) error {
	if err := AllowWrite(live, sel, ioctlBytes); err != nil {
		return err
	}
	if NeedsExtra(live) && !promptAccepted {
		return fmt.Errorf("a confirmação extra tem de ser feita por este processo, antes de gravar. Nada foi apagado")
	}
	return nil
}

func sameSerial(a, b string) bool {
	return normSerial(a) == normSerial(b)
}

func signaturesMatch(a, b string) bool {
	na, nb := normSig(a), normSig(b)
	if na == "" || nb == "" {
		return false
	}
	return na == nb
}

func normSig(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "{", "")
	s = strings.ReplaceAll(s, "}", "")
	s = strings.ReplaceAll(s, " ", "")
	return s
}

func normSerial(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func sameText(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}

func closeEnough(a, b uint64) bool {
	if a == 0 || b == 0 {
		return false
	}
	const slack = 16 << 20
	if a > b {
		return a-b <= slack
	}
	return b-a <= slack
}

// DescribeErase lista letras, rótulos e espaço usado que a gravação apaga.
func DescribeErase(f Facts) string {
	if len(f.Volumes) == 0 && len(f.Partitions) == 0 {
		return "Não encontrei partição nem letra neste disco. Gravar ainda apaga o disco inteiro."
	}
	var lines []string
	lines = append(lines, "Gravar apaga tudo neste disco:")
	for _, v := range f.Volumes {
		label := strings.TrimSpace(v.Label)
		if label == "" {
			label = "sem nome"
		}
		letter := strings.TrimSpace(v.Letter)
		if letter == "" {
			letter = "sem letra"
		}
		lines = append(lines, fmt.Sprintf("%s (%s) — %s em uso", letter, label, FormatBytes(v.Used())))
	}
	for _, p := range f.Partitions {
		kind := strings.TrimSpace(p.Type)
		if kind == "" {
			kind = "partição"
		}
		lines = append(lines, fmt.Sprintf("Partição %d, %s, %s", p.Index, kind, FormatBytes(p.Size)))
	}
	return strings.Join(lines, "\n")
}

func ExtraSentence(size uint64) string {
	return "Entendo que todos os dados deste disco de " + FormatBytes(size) + " serão apagados"
}

func WaitDone(started, now time.Time) bool {
	if started.IsZero() {
		return false
	}
	return !now.Before(started.Add(ExtraWait))
}
