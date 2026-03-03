package main

const (
	MaxLen     = 50
	SecretWord = "Секрет"
)

func main() {
	rawEvents := []string{
		"[INFO] Server started",
		"!Low disk space on /dev/sda1",
		"# Service comment: check database availability",
		"Короткая строка",
		"Очень длинная строка с секретом внутри: Секрет 12345, которую точно надо обрезать по лимиту",
		"", // Пустая строка для проверки
		"Привет, мир! Секрет успеха в коде.",
	}
}
