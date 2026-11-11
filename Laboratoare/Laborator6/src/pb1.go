package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Node struct {
	id         int
	ch         chan map[int]bool
	is_down    bool
	ids        map[int]bool
	neighbours []*Node
}

func send(node *Node, _wg *sync.WaitGroup) {

	defer _wg.Done()

	//daca nodul e down
	//nu mai trimitem nimic
	if node.is_down {
		return
	}

	//trimitem setul pe care un nod
	//il considera corect la toti vecinii
	for _, x := range node.neighbours {
		temp := make(map[int]bool)

		for a, b := range node.ids {
			temp[a] = b
		}

		x.ch <- temp
	}

}

func recv(node *Node, _wg *sync.WaitGroup) {

	defer _wg.Done()

	//daca nodul e down doar golim bufferu
	if node.is_down {
		n := len(node.ch)
		for i := 0; i < n; i++ {
			<-node.ch
		}

		return
	}

	//facem reuniune cu tot ce am primit de la vecini
	n := len(node.ch)
	for i := 0; i < n; i++ {
		msg := <-node.ch
		for i, x := range msg {
			node.ids[i] = x
		}
	}

}

var n int

func main() {
	file, _ := os.Open("input.txt")

	defer file.Close()

	scanner := bufio.NewScanner(file)

	scanner.Scan()

	n, _ := strconv.Atoi(scanner.Text())

	nodes := make([]*Node, n)
	for i := 0; i < n; i++ {
		nodes[i] = &Node{id: i, ch: make(chan map[int]bool, n), is_down: false, ids: map[int]bool{i: true}, neighbours: []*Node{}}
	}

	scanner.Scan()
	m, _ := strconv.Atoi(scanner.Text())

	scanner.Scan()
	diam, _ := strconv.Atoi(scanner.Text())

	for i := 0; i < m; i++ {
		scanner.Scan()

		data := strings.Split(scanner.Text(), " ")

		a, _ := strconv.Atoi(data[0])
		b, _ := strconv.Atoi(data[1])

		nodes[a].neighbours = append(nodes[a].neighbours, nodes[b])
	}

	s := 2
	down_nodes := 0
	iterations := (s + 1) * diam
	var wg sync.WaitGroup

	for iterations != 0 {

		//facem la runtime noduri down random
		if down_nodes < s {
			if rand.Float32() < 0.5 {
				id := rand.Intn(n)

				if nodes[id].is_down == false {
					nodes[id].is_down = true
					down_nodes++

					fmt.Printf("on iteration %v the node %v is down\n", iterations, id)
				}
			}
		}

		for i := 0; i < n; i++ {
			wg.Add(1)
			go send(nodes[i], &wg)
		}

		wg.Wait()

		for i := 0; i < n; i++ {
			wg.Add(1)
			go recv(nodes[i], &wg)
		}

		wg.Wait()
		iterations--

		fmt.Printf("\non iteration %v the set is distributed this way:\n", iterations)
		for i := 0; i < n; i++ {
			fmt.Printf("for node %v :", i)
			for a, b := range nodes[i].ids {
				if b {
					fmt.Printf(" %v", a)
				}

			}
			fmt.Println()

			/*
							on iteration 0 the set is distributed this way:
							for node 0 : 5 6 0 3 4 1 7
							for node 1 : 1 0 5 3 4 6 7
				picat ->	for node 2 : 2
							for node 3 : 3 7 0 4 6 1 5
							for node 4 : 7 0 5 3 6 1 4
							for node 5 : 5 4 1 6 0 7 3
				picat ->	for node 6 : 7 5 4 3 1 6
							for node 7 : 0 5 1 7 3 4 6

				in nodurile care nu sunt 1 sau 6 a ajuns informatia
				despre cele care nu sunt picate
			*/
		}
	}
}
