package excel

import (
	"fmt"
	"os"
	"syscall"
	"time"
)

func getCreationTime(path string) (time.Time, error) {
	info, err := os.Stat(path)
	if err != nil {
		return time.Time{}, err
	}

	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok {
		return time.Time{}, fmt.Errorf("no se pudo obtener Win32FileAttributeData")
	}

	return time.Unix(0, data.CreationTime.Nanoseconds()), nil
}

func obtenerFecha() {
	createdAt, err := getCreationTime("archivo.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Fecha de creación:", createdAt)
}
