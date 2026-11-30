package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Message1 struct {
	id_sender int
	op        string
	payload   int
}

type Node1 struct {
	id         int
	local_copy int
	ch         chan Message1
	is_primary bool
}

var nodes1 []*Node1
var global_ch1 chan int
var primary_node int

func run_node1(node *Node1) {
	for {
		msg := <-node.ch

		switch msg.op {
		case "R":
			//la Read doar trimtiem copia locala catre main
			global_ch1 <- node.local_copy
		case "W":

			//la Write
			if node.id != primary_node {
				//trimitem o cerere nodului primary sa devena nodul actual primary
				nodes1[primary_node].ch <- Message1{op: "SWAP", id_sender: node.id}
				//asteptam raspunsul ca am devenit primary
				<-node.ch
			}

			//dupa ce am devenit primary ne schimbam copia locala
			node.local_copy = msg.payload

			//trimitem mesaj la main ca s-a terminat cu succes
			global_ch1 <- 1

		case "SWAP":
			//nodul se scoate de pe primary
			node.is_primary = false
			//nodul care a trimis request-ul devine el primary
			nodes1[msg.id_sender].is_primary = true
			primary_node = msg.id_sender
			//ii confirmam cu un ACK ca swap-ul s a facut cu succes
			nodes1[msg.id_sender].ch <- Message1{op: "ACK", payload: node.local_copy}

		case "SYNC":
			//trimitem mesaje la toate nodurile sa isi schimbe copia locala
			//cu cea a primary ului
			for i := 0; i < len(nodes1); i++ {
				if i != node.id {
					nodes1[i].ch <- Message1{id_sender: node.id, op: "WCL", payload: node.local_copy}
				}
			}

			//asteptam ACK de la toate nodurile backup
			for i := 0; i < len(nodes1)-1; i++ {
				<-node.ch
			}

			//anuntam main-ul ca s a facut cu succes
			global_ch1 <- 1

		case "WCL":
			//schimbam copia noastra locala
			node.local_copy = msg.payload
			//trimitem mesaj ca s-a schimbat cu succes
			nodes1[primary_node].ch <- Message1{op: "ACK"}
		}

	}
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	data := strings.Fields(scanner.Text())

	n, _ := strconv.Atoi(data[0])
	m, _ := strconv.Atoi(data[1])

	nodes1 = make([]*Node1, n)
	global_ch1 = make(chan int)

	for i := 0; i < n; i++ {
		nodes1[i] = &Node1{id: i, local_copy: 0, ch: make(chan Message1, n), is_primary: false}
		go run_node1(nodes1[i])
	}

	primary_node = 0
	nodes1[primary_node].is_primary = true

	for i := 0; i < m; i++ {
		scanner.Scan()

		data = strings.Fields(scanner.Text())

		switch data[0] {
		case "R":
			id_node, _ := strconv.Atoi(data[1])
			temp := Message1{op: data[0]}

			nodes1[id_node].ch <- temp

			response := <-global_ch1
			fmt.Println(response)
		case "W":
			id_node, _ := strconv.Atoi(data[1])
			val, _ := strconv.Atoi(data[2])

			temp := Message1{op: data[0], payload: val}
			nodes1[id_node].ch <- temp

			<-global_ch1

		case "SYNC":
			temp := Message1{op: "SYNC"}
			nodes1[primary_node].ch <- temp

			<-global_ch1
		}

	}

	/*
		3 7
		W 1 10
		R 2
		0
		W 1 25
		R 1
		25
		SYNC
		R 0
		25
		R 2
		25
	*/
}
