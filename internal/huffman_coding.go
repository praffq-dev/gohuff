package internal

import (
	"bufio"
	"bytes"
	"container/heap"
	"encoding/json"
	"io"
	"os"
	"strings"
)

type Node struct {
	char  rune
	freq  int
	left  *Node
	right *Node
}

type PriorityQueue []*Node

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].freq < pq[j].freq
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*Node))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

func calculateFreqInFilePath(filepath string) (map[rune]int, error) {
	freq := make(map[rune]int)

	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	for {
		r, _, err := reader.ReadRune()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}
		freq[r]++
	}
	return freq, nil
}

func BuildTreeFromFreq(freq map[rune]int) *Node {
	pq := &PriorityQueue{}
	heap.Init(pq)

	for char, count := range freq {
		heap.Push(pq, &Node{char: char, freq: count})
	}

	for pq.Len() > 1 {
		left := heap.Pop(pq).(*Node)
		right := heap.Pop(pq).(*Node)
		heap.Push(pq, &Node{freq: left.freq + right.freq, left: left, right: right})
	}

	return heap.Pop(pq).(*Node)
}

func BuildHuffmanTreeFromFilePath(filepath string) (*Node, error) {
	freq, err := calculateFreqInFilePath(filepath)
	if err != nil {
		return nil, err
	}
	return BuildTreeFromFreq(freq), nil
}
func GenerateHuffmanCodes(node *Node, code string, codes map[rune]string) {
	if node.left == nil && node.right == nil {
		codes[node.char] = code
		return
	}
	GenerateHuffmanCodes(node.left, code+"0", codes)
	GenerateHuffmanCodes(node.right, code+"1", codes)
}

func Encode(text string, codes map[rune]string) string {
	var sb strings.Builder

	for _, char := range text {
		sb.WriteString(codes[char])
	}
	return sb.String()
}

func Decode(encoded string, root *Node) string {
	var sb strings.Builder
	curr := root

	for _, char := range encoded {
		if char == '0' {
			curr = curr.left
		} else {
			curr = curr.right
		}
		if curr.right == nil && curr.left == nil {
			sb.WriteRune(curr.char)
			curr = root
		}
	}
	return sb.String()
}

func CompressToFile(inputPath string, outputPath string) error {

	tree, err := BuildHuffmanTreeFromFilePath(inputPath)
	if err != nil {
		return err
	}
	codes := make(map[rune]string)
	GenerateHuffmanCodes(tree, "", codes)

	data, err := os.ReadFile(inputPath)
	if err != nil {
		return err
	}
	encoded := Encode(string(data), codes)

	paddingBits := (8 - len(encoded)%8) % 8
	encoded += strings.Repeat("0", paddingBits)

	var packed []byte
	for i := 0; i < len(encoded); i = i + 8 {
		var b byte

		for j := 0; j < 8; j++ {
			if encoded[i+j] == '1' {
				b |= 1 << (7 - j)
			}
		}
		packed = append(packed, b)
	}

	output, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer output.Close()

	freq, err := calculateFreqInFilePath(inputPath)
	if err != nil {
		return err
	}

	freqJSON, err := json.Marshal(freq)

	if err != nil {
		return err
	}

	output.Write(freqJSON)
	output.Write([]byte("\n"))

	output.Write([]byte{byte(paddingBits)})

	output.Write(packed)

	return nil
}

func DecompressToFile(inputPath string, outputPath string) error {
	data, err := os.ReadFile(inputPath)
	if err != nil {
		return err
	}

	header := data[:bytes.IndexByte(data, '\n')]
	body := data[bytes.IndexByte(data, '\n')+1:]

	var freq map[rune]int
	err = json.Unmarshal(header, &freq)

	tree := BuildTreeFromFreq(freq)
	if err != nil {
		return err
	}

	padding := int(body[0])
	packed := body[1:]

	var sb strings.Builder

	for _, b := range packed {
		for j := 7; j >= 0; j-- {
			if b&(1<<j) != 0 {
				sb.WriteByte('1')
			} else {
				sb.WriteByte('0')
			}
		}
	}

	bitString := sb.String()
	bitString = bitString[:len(bitString)-padding]

	decodedData := Decode(bitString, tree)
	os.WriteFile(outputPath, []byte(decodedData), 0644)
	return nil
}
