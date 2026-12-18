package entity

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrInvalidAmount  = errors.New("amount must be a decimal number with up to 2 decimal places (e.g. 150.00)")
	ErrAmountTooLarge = errors.New("amount exceeds the maximum of 9999999999.99")
)

// Money representa um valor monetário em centavos.
// Inteiros evitam os erros de arredondamento de ponto flutuante binário (float64).
type Money int64

// MaxAmount acompanha a coluna NUMERIC(12,2) do banco: 9.999.999.999,99.
const MaxAmount Money = 999_999_999_999

// maxIntegerDigits limita a parte inteira antes da conversão, impedindo overflow de int64.
const maxIntegerDigits = 15

// ParseMoney converte um decimal em texto ("150", "150.5", "150.50") para centavos, sem passar por float64.
// Valores com mais de 2 casas decimais são rejeitados em vez de arredondados silenciosamente.
func ParseMoney(s string) (Money, error) {
	s = strings.TrimSpace(s)

	negative := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")

	intPart, fracPart, hasDot := strings.Cut(s, ".")
	if !isDigits(intPart) || len(intPart) > maxIntegerDigits {
		return 0, ErrInvalidAmount
	}
	if hasDot && (len(fracPart) == 0 || len(fracPart) > 2 || !isDigits(fracPart)) {
		return 0, ErrInvalidAmount
	}

	units, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return 0, ErrInvalidAmount
	}

	var cents int64
	if hasDot {
		for len(fracPart) < 2 {
			fracPart += "0"
		}
		cents, _ = strconv.ParseInt(fracPart, 10, 64)
	}

	total := units*100 + cents
	if negative {
		total = -total
	}
	return Money(total), nil
}

// String devolve a representação canônica com exatamente 2 casas decimais ("150.00").
// É a mesma em REST, gRPC e GraphQL.
func (m Money) String() string {
	sign := ""
	v := int64(m)
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d", sign, v/100, v%100)
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
