package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Node struct {
	id         int
	state      string
	ch         chan string
	neighbours []*Node
}

func push(node *Node, _wg *sync.WaitGroup) {
	if node.state == "I" {
		//generam un vecin random in starea S
		next_i := rand.IntN(len(nodes))

		//verificam daca e S ca sa ii dam push (intial voiam ca cel generat sa fie S neaparat dar aparent se pot trimite si la I)
		if nodes[next_i].state == "S" {

			//ii trimitem ca acum e infectat
			nodes[next_i].ch <- "I"
		}
	}

	_wg.Done()
}

func recv(node *Node, wg *sync.WaitGroup) {
	state := "S"

	//verificam daca s a trimis ceva
	if len(node.ch) > 0 {
		state = <-node.ch
	}

	//schimbam starea
	if state == "I" {
		node.state = "I"
		infected++
	}

	wg.Done()
}

var nodes []*Node
var infected int
var pushes int

func main() {

	pushes = 0
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()

	data := strings.Fields(scanner.Text())

	n, _ := strconv.Atoi(data[0])
	m, _ := strconv.Atoi(data[1])
	nodes = make([]*Node, n)
	initial_infected, _ := strconv.Atoi(data[2])

	for i := 0; i < n; i++ {
		nodes[i] = &Node{id: i, ch: make(chan string, n), state: "S", neighbours: []*Node{}}
	}

	nodes[initial_infected].state = "I"
	infected = 1

	for i := 0; i < m; i++ {
		scanner.Scan()

		data = strings.Fields(scanner.Text())

		x, _ := strconv.Atoi(data[0])
		y, _ := strconv.Atoi(data[1])

		nodes[x].neighbours = append(nodes[x].neighbours, nodes[y])
		nodes[y].neighbours = append(nodes[y].neighbours, nodes[x])
	}

	iterations := 0
	var wg sync.WaitGroup

	for {

		iterations++

		for i := 0; i < n; i++ {
			if nodes[i].state == "I" {
				wg.Add(1)
				pushes++
				go push(nodes[i], &wg)

			}
		}

		wg.Wait()

		for i := 0; i < n; i++ {
			if nodes[i].state == "S" {
				wg.Add(1)
				go recv(nodes[i], &wg)
			}
		}

		wg.Wait()
		if infected == n {
			break
		}
	}

	fmt.Printf("%v, %v", iterations, pushes)

	/*
		rach@rachibook src % go run pb1.go
		4 4 0
		0 1
		0 2
		1 2
		2 3
		3, 6%
		rach@rachibook src % go run pb1.go
		4 4 0
		0 1
		0 2
		1 2
		2 3
		4, 9%
		rach@rachibook src % go run pb1.go
		4 4 0
		0 1
		0 2
		1 2
		2 3
		3, 6%
		rach@rachibook src %
	*/
}
