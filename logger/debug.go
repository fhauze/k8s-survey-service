package logger

import (
	"fmt"
	"runtime"
)

// DD (Dump and Die) - Mencetak variabel dan menghentikan aplikasi seketika
func DD(values ...interface{}) {
	_, file, line, ok := runtime.Caller(1)

	fmt.Println("\n--- 🛑 DUMP AND DIE ---")
	if ok {
		fmt.Printf("Lokasi: %s:%d\n", file, line)
	}

	for i, val := range values {
		fmt.Printf("[%d] Tipe: %T | Nilai: %+v\n", i, val, val)
	}
	fmt.Println("----------------------")
	// os.Exit(1)
}
