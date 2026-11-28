package log

// Logger интерфейс записи сообщений в журнал; разрешены только методы Print.
type Logger interface {
	// Print записывает сообщение из аргументов.
	Print(v ...any)
	// Println записывает сообщение из аргументов с завершающим переводом строки.
	Println(v ...any)
	// Printf записывает сообщение по строке формата.
	Printf(format string, v ...any)
}
