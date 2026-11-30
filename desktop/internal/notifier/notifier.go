package notifier

import (
	"context"
	"os/exec"
	"runtime"
	"strings"
)

// Notifier abstrai o envio de notificações nativas do SO.
type Notifier interface {
	Notify(ctx context.Context, title, body string) error
}

// NoopNotifier ignora notificações (seguro para testes unitários e servidores headless).
type NoopNotifier struct{}

// Notify não executa efeitos colaterais e sempre retorna nil.
func (NoopNotifier) Notify(context.Context, string, string) error {
	return nil
}

// OSNotifier envia notificações desktop de melhor esforço usando ferramentas nativas do SO.
type OSNotifier struct{}

// NewOSNotifier retorna um notificador nativo adequado ao SO atual.
func NewOSNotifier() *OSNotifier {
	return &OSNotifier{}
}

// Notify dispara uma notificação desktop de forma não bloqueante e tolerante a falhas.
func (OSNotifier) Notify(ctx context.Context, title, body string) error {
	cleanTitle := strings.TrimSpace(title)
	cleanBody := strings.TrimSpace(body)
	if cleanTitle == "" && cleanBody == "" {
		return nil
	}

	if runtime.GOOS != "linux" {
		return nil
	}

	bin, err := exec.LookPath("notify-send")
	if err != nil {
		return nil
	}

	cmd := exec.CommandContext(ctx, bin, "--app-name=Artisan Store", cleanTitle, cleanBody)
	if runErr := cmd.Run(); runErr != nil {
		return nil
	}
	return nil
}
