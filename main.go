package main

import (
	"fmt"
	"gohuff/internal"
)

func main() {

	var filepath string

	fmt.Print("Enter filepath: ")
	_, err := fmt.Scan(&filepath)

	if err != nil {
		fmt.Println(err)
		return
	}

	internal.CompressToFile(filepath, "compressed.bin")
	internal.DecompressToFile("compressed.bin", "decompressed.txt")
}
