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

type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Node struct {
	id          int
	x           int
	maj         int
	mult        int
	isByzantine bool
	inbox       chan Message
}

var n int
var s int
var nodes []*Node

func send(node *Node, r int, wg *sync.WaitGroup) {
	defer wg.Done()

	val := node.x

	if r == 2 {
		//in runda doi trimitem valoarea majoritara
		val = node.maj
	}

	//in runda 1 nodul trimite valoarea sa curenta
	//daca e bizantin trimite valori random :(
	for _, dest := range nodes {

		msgVal := val

		if node.isByzantine {
			msgVal = rand.Intn(2)
		}

		dest.inbox <- Message{SenderID: node.id, Round: r, Value: msgVal}
	}
}

func recv(node *Node, r int, wg *sync.WaitGroup) {
	defer wg.Done()

	if r == 1 {
		//in runda 1 calculam votul majoritar si mult acestuia
		count := len(node.inbox)
		no1 := 0
		no0 := 0

		for i := 0; i < count; i++ {
			temp := <-node.inbox
			if temp.Value == 1 {
				no1++
			} else {
				no0++
			}
		}

		if no1 >= n/2+1 {
			node.maj = 1
			node.mult = no1
		} else {
			node.maj = 0
			node.mult = no0
		}
	} else {
		//primim mesajul de la lider
		tieMsg := <-node.inbox

		//verificam daca e supermajoritate
		if node.mult > n/2+s {
			node.x = node.maj
		} else {
			node.x = tieMsg.Value
		}
	}

}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	data := strings.Split(scanner.Text(), " ")
	n, _ = strconv.Atoi(data[0])
	s, _ = strconv.Atoi(data[1])

	scanner.Scan()
	vals := scanner.Text()

	for i := 0; i < n; i++ {
		value := int(vals[i] - '0')
		if i < s {
			temp := &Node{id: i, x: value, maj: -1, mult: -1, isByzantine: true, inbox: make(chan Message, n)}
			nodes = append(nodes, temp)
		} else {
			temp := &Node{id: i, x: value, maj: -1, mult: -1, isByzantine: false, inbox: make(chan Message, n)}
			nodes = append(nodes, temp)
		}

	}

	for t := 0; t <= s+1; t++ {
		var wg sync.WaitGroup

		//runda 1: nodul difuzeaza valuarea sa curenta
		for _, node := range nodes {
			wg.Add(1)
			go send(node, 1, &wg)
		}
		wg.Wait()

		//runda 1: nodul primeste valoarea de la vecinii sai
		for _, node := range nodes {
			wg.Add(1)
			go recv(node, 1, &wg)
		}
		wg.Wait()

		//runda 2: nodul lider trimite valoarea majoritara
		wg.Add(1)
		go send(nodes[t], 2, &wg)
		wg.Wait()

		//runda 2: actualizarea starii
		for _, node := range nodes {
			wg.Add(1)
			go recv(node, 2, &wg)
		}
		wg.Wait()
	}

	for _, node := range nodes {
		if !node.isByzantine {
			fmt.Println(node.x)
			break
		}
	}
}
