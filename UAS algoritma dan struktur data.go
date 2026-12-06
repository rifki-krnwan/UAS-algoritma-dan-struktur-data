
package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func tampilkanPapan(papan [][]string, ukuran int) {
	fmt.Println("\n===== TIC TAC TOE =====")

	for i := 0; i < ukuran; i++ {
		for j := 0; j < ukuran; j++ {
			fmt.Printf(" %2s ", papan[i][j])
		}
		fmt.Println()
	}
}

func cekMenang(papan [][]string, ukuran int, simbol string) bool {
	// Arah pemeriksaan: horizontal, vertikal, dan diagonal
	arah := [][2]int{
		{0, 1},
		{1, 0},
		{1, 1},
		{1, -1},
	}

	for i := 0; i < ukuran; i++ {
		for j := 0; j < ukuran; j++ {
			if papan[i][j] != simbol {
				continue
			}

			for _, a := range arah {
				menang := true

				for k := 1; k < 4; k++ {
					baris := i + a[0]*k
					kolom := j + a[1]*k

					if baris < 0 || baris >= ukuran ||
						kolom < 0 || kolom >= ukuran ||
						papan[baris][kolom] != simbol {
						menang = false
						break
					}
				}

				if menang {
					return true
				}
			}
		}
	}

	return false
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	var ukuran int

	fmt.Println("===== GAME TIC TAC TOE =====")
	fmt.Println("Pilih ukuran papan:")
	fmt.Println("1. 4 x 4")
	fmt.Println("2. 5 x 5")
	fmt.Println("3. 6 x 6")
	fmt.Print("Pilihan: ")

	input, _ := reader.ReadString('\n')
	pilihan, err := strconv.Atoi(strings.TrimSpace(input))

	if err != nil || pilihan < 1 || pilihan > 3 {
		fmt.Println("Pilihan tidak valid!")
		return
	}

	ukuran = pilihan + 3

	// Membuat papan permainan
	papan := make([][]string, ukuran)

	for i := 0; i < ukuran; i++ {
		papan[i] = make([]string, ukuran)

		for j := 0; j < ukuran; j++ {
			papan[i][j] = strconv.Itoa(i*ukuran + j + 1)
		}
	}

	pemain := "X"
	totalKotak := ukuran * ukuran

	// Perulangan permainan
	for giliran := 0; giliran < totalKotak; giliran++ {
		tampilkanPapan(papan, ukuran)

		fmt.Printf("\nGiliran pemain %s", pemain)
		fmt.Print("\nMasukkan nomor kotak: ")

		input, _ = reader.ReadString('\n')
		posisi, err := strconv.Atoi(strings.TrimSpace(input))

		if err != nil || posisi < 1 || posisi > totalKotak {
			fmt.Println("Nomor kotak tidak valid!")
			giliran--
			continue
		}

		baris := (posisi - 1) / ukuran
		kolom := (posisi - 1) % ukuran

		if papan[baris][kolom] == "X" ||
			papan[baris][kolom] == "O" {
			fmt.Println("Kotak sudah terisi!")
			giliran--
			continue
		}

		papan[baris][kolom] = pemain

		// Memeriksa pemenang
		if cekMenang(papan, ukuran, pemain) {
			tampilkanPapan(papan, ukuran)
			fmt.Printf("\nSELAMAT! PEMAIN %s MENANG!\n", pemain)
			return
		}

		// Pergantian pemain
		if pemain == "X" {
			pemain = "O"
		} else {
			pemain = "X"
		}
	}

	tampilkanPapan(papan, ukuran)
	fmt.Println("\nPermainan berakhir SERI!")
}
