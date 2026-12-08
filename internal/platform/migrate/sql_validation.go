package migrate

import (
	"fmt"
	"strings"
)

func validateMigrationSQL(name, sqlText string) error {
	var words []string
	for i := 0; i < len(sqlText); {
		switch {
		case sqlText[i] == '-' && i+1 < len(sqlText) && sqlText[i+1] == '-':
			i = skipLineComment(sqlText, i+2)
		case sqlText[i] == '/' && i+1 < len(sqlText) && sqlText[i+1] == '*':
			var err error
			i, err = skipBlockComment(sqlText, i+2)
			if err != nil {
				return fmt.Errorf("migration %s: %w", name, err)
			}
		case sqlText[i] == '\'':
			i = skipQuotedString(sqlText, i, isEscapeString(sqlText, i))
		case sqlText[i] == '"':
			i = skipQuotedIdentifier(sqlText, i)
		case sqlText[i] == '$':
			if delimiter, ok := dollarQuoteDelimiter(sqlText[i:]); ok {
				end := strings.Index(sqlText[i+len(delimiter):], delimiter)
				if end < 0 {
					return fmt.Errorf("migration %s: unterminated dollar-quoted string", name)
				}
				i += len(delimiter) + end + len(delimiter)
			} else {
				i++
			}
		case sqlText[i] == ';':
			if err := rejectTransactionStatement(name, words); err != nil {
				return err
			}
			words = words[:0]
			i++
		case isSQLWordByte(sqlText[i]):
			start := i
			for i < len(sqlText) && isSQLWordByte(sqlText[i]) {
				i++
			}
			words = append(words, strings.ToUpper(sqlText[start:i]))
		default:
			i++
		}
	}
	return rejectTransactionStatement(name, words)
}

func rejectTransactionStatement(name string, words []string) error {
	if len(words) == 0 {
		return nil
	}
	command := words[0]
	rejected := command == "BEGIN" || command == "COMMIT" || command == "END" ||
		command == "ROLLBACK" || command == "ABORT" || command == "SAVEPOINT"
	rejected = rejected || (command == "START" && hasTransactionQualifier(words))
	rejected = rejected || (command == "PREPARE" && hasTransactionQualifier(words))
	rejected = rejected || command == "RELEASE"
	if rejected {
		return fmt.Errorf("migration %s contains transaction-control statement %s; the runner manages transactions", name, command)
	}
	return nil
}

func hasTransactionQualifier(words []string) bool {
	return len(words) > 1 && (words[1] == "TRANSACTION" || words[1] == "WORK")
}

func skipLineComment(text string, i int) int {
	for i < len(text) && text[i] != '\n' {
		i++
	}
	return i
}

func skipBlockComment(text string, i int) (int, error) {
	depth := 1
	for i < len(text) {
		switch {
		case i+1 < len(text) && text[i] == '/' && text[i+1] == '*':
			depth++
			i += 2
		case i+1 < len(text) && text[i] == '*' && text[i+1] == '/':
			depth--
			i += 2
			if depth == 0 {
				return i, nil
			}
		default:
			i++
		}
	}
	return 0, fmt.Errorf("unterminated block comment")
}

func skipQuotedString(text string, i int, escape bool) int {
	i++
	for i < len(text) {
		if escape && text[i] == '\\' && i+1 < len(text) {
			i += 2
			continue
		}
		if text[i] == '\'' {
			if i+1 < len(text) && text[i+1] == '\'' {
				i += 2
				continue
			}
			return i + 1
		}
		i++
	}
	return i
}

func skipQuotedIdentifier(text string, i int) int {
	i++
	for i < len(text) {
		if text[i] == '"' {
			if i+1 < len(text) && text[i+1] == '"' {
				i += 2
				continue
			}
			return i + 1
		}
		i++
	}
	return i
}

func isEscapeString(text string, quote int) bool {
	if quote == 0 || (text[quote-1] != 'e' && text[quote-1] != 'E') {
		return false
	}
	return quote < 2 || !isSQLWordByte(text[quote-2])
}

func dollarQuoteDelimiter(text string) (string, bool) {
	if len(text) == 0 || text[0] != '$' {
		return "", false
	}
	for i := 1; i < len(text); i++ {
		if text[i] == '$' {
			return text[:i+1], true
		}
		if i == 1 && !isDollarTagStart(text[i]) {
			return "", false
		}
		if !isDollarTagByte(text[i]) {
			return "", false
		}
	}
	return "", false
}

func isDollarTagStart(value byte) bool {
	return value == '_' || value >= 'a' && value <= 'z' || value >= 'A' && value <= 'Z'
}

func isDollarTagByte(value byte) bool {
	return isDollarTagStart(value) || value >= '0' && value <= '9'
}

func isSQLWordByte(value byte) bool {
	return isDollarTagByte(value) || value == '$'
}
