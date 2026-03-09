package main

import (
	"fmt"
	"strings"
)

const (
	MaxLen     = 50
	SecretWord = "Секрет"
)

func main() {
	var skippedCount int

	rawEvents := []string{
		"[INFO] Server started",
		"!Low disk space on /dev/sda1",
		"# Service comment: check database availability",
		"Короткая строка",
		"Очень длинная строка с секретом внутри: Секрет 12345, которую точно надо обрезать по лимиту",
		"",
		"Привет, мир! Секрет успеха в коде.",
	}

	cleanLogs := make([]string, 0, len(rawEvents))

	for _, line := range rawEvents {
		runes := []rune(line)
		if len(runes) > 0 {
			switch runes[0] {
			case '#':
				skippedCount++
				fmt.Println("Пропущен комментарий")
				continue
			case '!':
				fmt.Println("--> Внимание: обнаружен лог с высоким приоритетом!")
			}
			line = strings.ReplaceAll(line, SecretWord, "***")

			currentRunes := []rune(line)
			if len(currentRunes) > MaxLen {
				line = string(currentRunes[:MaxLen]) + "..."
			}
			cleanLogs = append(cleanLogs, line)
		}
	}

	fmt.Println("\n--- ОБРАБОТАННЫЕ ЛОГИ ---")
	for i, log := range cleanLogs {
		fmt.Printf("%02d. %s\n", i+1, log)
	}

	fmt.Println("\n--- ИТОГО ---")
	fmt.Printf("Успешно очищено: %d\n", len(cleanLogs))
	fmt.Printf("Пропущено комментов: %d\n", skippedCount)
}
