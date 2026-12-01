package helper

import (
	"fmt"
	"time"
)

func Retry(tentativas int, espera time.Duration, fn func() error) error {
	for i := 0; i < tentativas; i++ {
		if err := fn(); err == nil {
			return nil
		}

		if i == tentativas-1 {
			return fmt.Errorf("failed after %d attempts", tentativas)
		}

		espera := espera * time.Duration(i+1)
		time.Sleep(espera)

		fmt.Printf("Tentativa %d falhou, tentando novamente em %v...\n", i+1, espera)
	}

	return fmt.Errorf("failed after %d attempts", tentativas)
}
