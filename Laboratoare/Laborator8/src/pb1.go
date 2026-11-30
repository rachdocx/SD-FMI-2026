package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Message struct {
	id_sender int
	op        string
	payload   int
}

type Node struct {
	id         int
	local_copy int
	ch         chan Message
}

var nodes []*Node
var global_ch chan int

func run_node(node *Node) {
	for {
		msg := <-node.ch

		switch msg.op {
		case "R":
			//daca avem Read doar intoarcem valoarea
			//copiei locale
			global_ch <- node.local_copy

		case "W":
			//daca avem Write
			if node.id == 0 {
				//daca sunt primary schimb copia mea locala
				node.local_copy = msg.payload

				//trimit un mesaj de W1 catre toate nodurile
				//sa isi schimbe copia locala cu copia locala
				//a primary-ului
				//(WCL inseamna update al copiei locale, WriteCopieLocala)
				for _, nod := range nodes {
					if nod != node {
						nod.ch <- Message{id_sender: node.id, op: "WCL", payload: node.local_copy}
					} //<- nu am pus ca payload msg.payload am pus chiar copia locala a primary-ului, poate e mai realist
				}

				//blocam rutina pana primim ACK de la
				//toate nodurile care trebuie sa isi schimbe
				//copia locala	(W4)
				for i := 0; i < len(nodes)-1; i++ {
					<-node.ch
				}

				// anunt nodul care a initializat cererea ca s a terminat (W5)
				if msg.id_sender == 0 {
					global_ch <- 1 //daca eu am facut cererea deblochez main-ul
				} else {
					nodes[msg.id_sender].ch <- Message{op: "D"} //daca a facut-o altcineva, anunt pe el ca poate sa deblocheze main-ul (Done)
				}

			} else {
				nodes[0].ch <- Message{id_sender: node.id, op: "W", payload: msg.payload}
			}
		case "WCL":
			//schimb copia mea locala
			node.local_copy = msg.payload
			//trimit ack ca am terminat
			nodes[0].ch <- Message{op: "ACK"}
		case "D":
			//daca sunt Done eliberez main-ul
			global_ch <- 1
		}

	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	data := strings.Fields(scanner.Text())

	n, _ := strconv.Atoi(data[0])
	m, _ := strconv.Atoi(data[1])

	nodes = make([]*Node, n)
	global_ch = make(chan int)

	for i := 0; i < n; i++ {
		nodes[i] = &Node{id: i, local_copy: 0, ch: make(chan Message, n)}
		// pornim fiecare nod sa asculte mesaje
		go run_node(nodes[i])
	}

	for i := 0; i < m; i++ {
		scanner.Scan()
		data = strings.Fields(scanner.Text())

		switch data[0] {
		case "R":
			//facem un mesaj de Read
			id_node, _ := strconv.Atoi(data[1])
			temp := Message{op: data[0]}

			//trimitem nodului mesajul de Read
			nodes[id_node].ch <- temp

			//afisam raspunsul trimis prin canalul global
			response := <-global_ch
			fmt.Println(response)

		case "W":
			id_node, _ := strconv.Atoi(data[1])
			val, _ := strconv.Atoi(data[2])

			//facem un mesaj de Write
			temp := Message{op: data[0], payload: val}
			nodes[id_node].ch <- temp

			//blocam main ul pana nu primim Response ca
			//s a terminat write-ul
			<-global_ch
		}
	}

	/*
		3 5
		R 1
		0
		W 2 42
		R 1
		42
		W 0 99
		R 2
		99
	*/
}
