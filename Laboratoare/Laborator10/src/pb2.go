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

type Node1 struct {
	id    int
	value float64
	ch    chan float64
}

func push1(node_i *Node1, node_j *Node1, _wg *sync.WaitGroup) {
	defer _wg.Done()
	//la push trimitem valoarea noastra catre alt nod
	node_j.ch <- node_i.value
}

func pull1(node *Node1, _wg *sync.WaitGroup) {

	defer _wg.Done()
	//la pull tragem valoarea de pe canal si facem media
	val := <-node.ch
	node.value = (val + node.value) / 2
}

var nodes1 []*Node1

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	data := strings.Fields(scanner.Text())

	var wg sync.WaitGroup

	n, _ := strconv.Atoi(data[0])
	iterations, _ := strconv.Atoi(data[1])
	nodes1 = make([]*Node1, n)
	scanner.Scan()
	data = strings.Fields(scanner.Text())

	for i := 0; i < n; i++ {
		value, _ := strconv.ParseFloat(data[i], 64)
		nodes1[i] = &Node1{id: i, value: value, ch: make(chan float64, 1)}
	}

	for iterations != 0 {
		//generam un nod random
		next_i := rand.IntN(len(nodes1))

		//generam un nod random
		next_j := rand.IntN(len(nodes1))

		//in caz ca sunt egale nodurile generate generam pana nu mai sunt
		for next_j == next_i {
			next_j = rand.IntN(len(nodes1))
		}

		wg.Add(2)
		//trimitem pe canalul lui j, valoarea lui i
		go push1(nodes1[next_i], nodes1[next_j], &wg)
		//trimitem pe canalul lui i, valoarea lui j
		go push1(nodes1[next_j], nodes1[next_i], &wg)
		wg.Wait()

		wg.Add(2)
		//vedem ce valori am primit pe canale si facem media
		go pull1(nodes1[next_i], &wg)
		go pull1(nodes1[next_j], &wg)
		wg.Wait()

		iterations--
	}

	for _, n := range nodes1 {
		fmt.Printf("%.4f ", n.value)
	}

	/*
		rach@rachibook src % go run pb2.go
		4 3
		1.0 7.0 3.4 2.5
		1.9750 7.0000 2.4625 2.4625 %

		rach@rachibook src % go run pb2.go
		4 3
		1.0 7.0 3.4 2.5
		2.2000 4.6000 4.6000 2.5000 %

		rach@rachibook src % go run pb2.go
		4 3
		1.0 7.0 3.4 2.5
		1.0000 4.5250 4.5250 3.8500 %

		rach@rachibook src % go run pb2.go
		4 100
		1.0 7.0 3.4 2.5				<- LA ITERATII MULTE CHIAR CONVERG CATRE MEDIE
		3.4750 3.4750 3.4750 3.4750 %
	*/
}
