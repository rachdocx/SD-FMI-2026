package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// operatii:
// operatia de inserare pe pozitia pos
func ins(pos int, c rune, s []rune) []rune {
	return slices.Insert(s, pos, c)
}

// stergere pe pozitia pos
func del(pos int, s []rune) []rune {
	return slices.Delete(s, pos, pos+1)
}

// regulile functiei IT
func IT(a Message, b Message) Message {
	if a.op == "INS" && b.op == "INS" {
		if b.pos < a.pos || (b.pos == a.pos && b.id_sender < a.id_sender) {
			a.pos++
		}
	}

	if a.op == "INS" && b.op == "DEL" {
		if b.pos < a.pos {
			a.pos--
		}
	}

	if a.op == "DEL" && b.op == "INS" {
		if b.pos <= a.pos {
			a.pos++
		}
	}

	if a.op == "DEL" && b.op == "DEL" {
		if b.pos < a.pos {
			a.pos--
		} else if b.pos == a.pos {
			a.op = "NOOP"
		}
	}

	return a
}

type Message struct {
	id_sender int
	op        string
	pos       int
	chr       rune
}

type Server struct {
	main_copy []rune
	ch        chan Message
	buff      []Message
}

func (server *Server) run_server() {
	for {
		msg := <-server.ch
		switch msg.op {
		case "INS":

			server.main_copy = ins(msg.pos, msg.chr, server.main_copy)
			for i := 0; i < len(clients); i++ {

				if i != msg.id_sender { //pastram id-ul clientului care a trimis mesaj cu operatia
					temp := Message{id_sender: msg.id_sender, op: "INS_SERVER", pos: msg.pos, chr: msg.chr}

					clients[i].ch <- temp
				}
			}

			for i := 0; i < len(clients)-1; i++ {
				<-server.ch
			}

			clients[msg.id_sender].ch <- Message{op: "DONE"}
		case "DEL":

			server.main_copy = del(msg.pos, server.main_copy)
			for i := 0; i < len(clients); i++ {

				if i != msg.id_sender { //pastram id-ul clientului care a creat operatia (trebuie la IT)
					temp := Message{id_sender: msg.id_sender, op: "DEL_SERVER", pos: msg.pos}

					clients[i].ch <- temp
				}

			}

			for i := 0; i < len(clients)-1; i++ {
				<-server.ch
			}

			clients[msg.id_sender].ch <- Message{op: "DONE"}
		case "NOOP":
			//operatia a devenit noop, nu are ce sa schimbe
			clients[msg.id_sender].ch <- Message{op: "DONE"}
		}
	}
}

type Client struct {
	local_copy []rune
	ch         chan Message
	buff       []Message
}

func (client *Client) run_client() {

	for {
		msg := <-client.ch
		switch msg.op {
		case "INS": //              pozitia  caracterul   copia locala
			client.local_copy = ins(msg.pos, msg.chr, client.local_copy)
			client.buff = append(client.buff, msg)
		case "DEL": //             pozitia      copia locala
			client.local_copy = del(msg.pos, client.local_copy)
			client.buff = append(client.buff, msg)
		case "READ":
			global_ch <- client.local_copy
		case "SYNC":
			for _, op := range client.buff {
				server.ch <- op
				<-client.ch
			}

			client.buff = nil
			global_ack <- Message{op: "ACk"}
		case "INS_SERVER":
			op := msg
			op.op = "INS"

			temp_buff := []Message{}

			for _, m := range client.buff {
				temp_buff = append(temp_buff, IT(m, op))
				op = IT(op, m)
			}

			client.local_copy = ins(op.pos, op.chr, client.local_copy)
			client.buff = temp_buff
			server.ch <- Message{op: "ACK"}
		case "DEL_SERVER":
			op := msg
			op.op = "DEL"

			temp_buff := []Message{}

			for _, m := range client.buff {
				temp_buff = append(temp_buff, IT(m, op))
				op = IT(op, m)
			}

			if op.op == "DEL" { //daca a devenit NOOP nu stergem nimic
				client.local_copy = del(op.pos, client.local_copy)
			}
			client.buff = temp_buff
			server.ch <- Message{op: "ACK"}
		}

	}
}

var global_ch chan []rune
var global_ack chan Message
var server Server
var clients []*Client

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	data := strings.Fields(scanner.Text())

	n, _ := strconv.Atoi(data[0])
	m, _ := strconv.Atoi(data[1])

	clients = make([]*Client, n)
	server = Server{main_copy: make([]rune, 0), ch: make(chan Message, n)}
	global_ch = make(chan []rune)
	global_ack = make(chan Message)

	go server.run_server()

	for i := 0; i < n; i++ {
		clients[i] = &Client{local_copy: make([]rune, 0), ch: make(chan Message, n), buff: make([]Message, 0)}
		go clients[i].run_client()
	}

	for i := 0; i < m; i++ {
		scanner.Scan()
		data = strings.Fields(scanner.Text())

		switch data[0] {
		case "INS":
			id_client, _ := strconv.Atoi(data[1])
			pos, _ := strconv.Atoi(data[2])
			c := []rune(data[3])[0]

			temp := Message{id_sender: id_client, op: "INS", pos: pos, chr: c}
			clients[id_client].ch <- temp
		case "DEL":
			id_client, _ := strconv.Atoi((data[1]))
			pos, _ := strconv.Atoi(data[2])

			temp := Message{id_sender: id_client, op: "DEL", pos: pos}
			clients[id_client].ch <- temp
		case "SYNC":
			for _, n := range clients {
				temp := Message{id_sender: 0, op: "SYNC"}
				n.ch <- temp

				<-global_ack
			}
		case "READ":
			id_client, _ := strconv.Atoi(data[1])

			temp := Message{id_sender: 0, op: "READ"}
			clients[id_client].ch <- temp

			response := <-global_ch
			s := string(response)
			fmt.Printf("\"%s\"\n", s)
		}

	}

	/*
		INPUT 1:

			2 10
			INS 0 0 a
			INS 0 1 b
			SYNC
			INS 0 0 X
			DEL 1 1
			READ 0
			"Xab"
			READ 1
			"a"
			SYNC
			READ 0
			"Xa"
			READ 1
			"Xa"

	*/

	/*
		INPUT 2:
			3 14
			INS 0 0 a
			INS 0 1 b
			INS 0 2 c
			SYNC
			INS 1 1 Y
			INS 2 1 X
			DEL 0 2
			READ 0
			READ 1
			READ 2
			SYNC
			READ 0
			READ 1
			READ 2
			"ab"
			"aYbc"
			"aXbc"
			"aYXb"
			"aYXb"
			"aYXb"
	*/
}
