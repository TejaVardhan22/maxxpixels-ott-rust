package logger

import (
	"log"
	"os"
)

func Init(level string) {
	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	log.SetPrefix("[MaxxPixels] ")
	log.Printf("Logger initialized at level: %s", level)
}

func Flush() {
	log.Println("Logger flushed")
}
