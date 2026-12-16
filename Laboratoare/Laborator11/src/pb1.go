package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Message struct {
	id int
	x  []float64
}

type Node struct {
	id         int
	ch         chan Message
	a          []float64
	b          float64
	x          []float64
	z          float64
	neighbours []*Node
	degree     int
}

func send_est(node *Node, _wg *sync.WaitGroup) {
	defer _wg.Done()

	// trimitem estimarea noastra
	for _, n := range node.neighbours {
		n.ch <- Message{id: node.id, x: node.x}
	}
}

func recv_est(node *Node, _wg *sync.WaitGroup) {
	defer _wg.Done()

	//pasul 1
	z := make([]float64, n)
	// calcultam weight[i][i] inmultim cu vectorul x
	for i := 0; i < n; i++ {
		z[i] = weights[node.id][node.id] * node.x[i]
	}

	// adunam vectorii primiti, inmultiti cu weight urile lor, cu vectorul initial
	for i := 0; i < node.degree; i++ {
		msg := <-node.ch

		for j := 0; j < n; j++ {
			z[j] += weights[node.id][msg.id] * msg.x[j]
		}
	}

	//pasul 2
	//calculam norma
	norma := 0.0
	for i := 0; i < n; i++ {
		norma += node.a[i] * node.a[i]
	}

	// produsul ai transpus * z calculat anterior
	aiTzi := 0.0
	for i := 0; i < n; i++ {
		aiTzi += node.a[i] * z[i]
	}

	// calculam proiectia pe hiperplan
	rez := (aiTzi - node.b) / norma

	temp := make([]float64, n)

	for i := 0; i < n; i++ {
		temp[i] = z[i] - rez*node.a[i]
	}

	//actualizam estimarea cu proiectia pe hiperplan
	node.x = temp
}

var nodes []*Node
var n int
var weights [][]float64

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()

	data := strings.Fields(scanner.Text())

	m, _ := strconv.Atoi(data[0])
	n, _ = strconv.Atoi(data[1])
	e, _ := strconv.Atoi(data[2])
	iterations, _ := strconv.Atoi(data[3])
	nodes = make([]*Node, m)

	//citim ecuatiile si alocam nodurile
	for i := 0; i < m; i++ {
		scanner.Scan()
		data = strings.Fields(scanner.Text())

		var temp []float64

		for j := 0; j < len(data)-1; j++ {
			val, _ := strconv.ParseFloat(data[j], 64)
			temp = append(temp, val)
			//estimarea x e un vector initializat cu 0 initial, iar degree e 0
			nodes[i] = &Node{id: i, ch: make(chan Message, m), x: make([]float64, n), a: temp, degree: 0}
		}

		// termenul liber b
		val, _ := strconv.ParseFloat(data[len(data)-1], 64)
		nodes[i].b = val
	}

	for i := 0; i < e; i++ {
		scanner.Scan()
		data := strings.Fields(scanner.Text())

		x, _ := strconv.Atoi(data[0])
		y, _ := strconv.Atoi(data[1])
		// adaugam vecinii in listele de vecini
		nodes[x].neighbours = append(nodes[x].neighbours, nodes[y])
		nodes[y].neighbours = append(nodes[y].neighbours, nodes[x])

		//crestem gradele
		nodes[x].degree++
		nodes[y].degree++
	}

	// calculam matricea de weights
	weights = make([][]float64, m)
	for i := 0; i < m; i++ {
		weights[i] = make([]float64, m)
	}

	// formula din lab
	for i := 0; i < m; i++ {
		sum := 0.0
		for _, n := range nodes[i].neighbours {
			weights[i][n.id] = 1.0 / float64(1+max(nodes[i].degree, n.degree))
			sum += weights[i][n.id]
		}
		weights[i][i] = 1.0 - sum
	}

	var wg sync.WaitGroup

	for iterations != 0 {

		// toate nodurile isi trimit concurent estimarea
		for i := 0; i < m; i++ {
			wg.Add(1)
			go send_est(nodes[i], &wg)
		}

		// toate nodurile asteapta trimiterea
		wg.Wait()

		// toate nodurile citesc ce au primit si isi calculeaza estimarea
		for i := 0; i < m; i++ {
			wg.Add(1)
			go recv_est(nodes[i], &wg)
		}
		wg.Wait()
		iterations--
	}

	for _, n := range nodes {
		for _, x := range n.x {
			fmt.Printf("%.4f ", x)

		}
		fmt.Printf("\n")
	}

	/*
		3 2 3 50
		1 1 2
		1 -1 0
		2 3 5
		0 1
		1 2
		0 2
		1.0000 1.0000
		1.0000 1.0000
		1.0000 1.0000
	*/
}
