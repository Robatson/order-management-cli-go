package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// orders
type Order struct {
	ID     int
	Type   string
	Symbol string
	Price  float64
	Amount int
}

// ORDER MANAGEMENT using interface
type OrderMangement interface {
	AddOrder(order Order) error
	UpdateOrder(id int, order Order) error
	DeleteOrder(id int, order Order) error
	ViewOrders()
	SearchOrders(id int, order Order) error
}

// exchange struct using map
type Exchange struct {
	orders map[int]Order
	nextID int //this is for assigning new next order
}

// exchange pointer
func NewExchange() *Exchange {
	return &Exchange{
		orders: make(map[int]Order),
		nextID: 1,
	}

}

// adding new order to the exchange

func (e *Exchange) AddOrder(order Order) error {
	order.ID = e.nextID // new ID
	e.orders[e.nextID] = order
	e.nextID++
	return nil
}

func (e *Exchange) UpdateOrder(id int, order Order) error {
	if _, exists := e.orders[id]; !exists { // check if order exists
		return errors.New("order not found")
	}
	order.ID = id
	e.orders[id] = order
	return nil
}

func (e *Exchange) DeleteOrder(id int) error {
	if _, exists := e.orders[id]; !exists { // check if order exists
		return errors.New("order not found")
	}
	delete(e.orders, id) //delete
	return nil
}

// for view orders
func (e *Exchange) ViewOrders() {
	if len(e.orders) == 0 {
		fmt.Println("No Order found")
		return
	}
	fmt.Print("Orders :")
	for _, order := range e.orders {

		fmt.Printf("ID:%d Type:%s Symbol:%s Price:%.2f Amount:%.2f\n", order.ID, order.Type, order.Symbol, order.Price, order.Amount)
	}
}

// for searching order

func (e *Exchange) SearchOrders(symbol string) error {
	found := false //boolean condition
	for _, order := range e.orders {
		if strings.EqualFold(order.Symbol, symbol) {
			if !found {
				fmt.Println("Matching orders ")
				found = true
			}
			fmt.Printf("ID:%d Type:%s Symbol:%s Price:%.2f Amount:%.2f\n", order.ID, order.Type, order.Symbol, order.Price, order.Amount)
		}
	}
	if !found {
		return errors.New("No matching orders found")
	}
	return nil
}

// read userinput

func readInput(prompt string) string {
	reader := bufio.NewReader(os.Stdin)
	fmt.Println(prompt)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}

// starting of main function
func main() {
	// create a new exchange
	exchange := NewExchange()

	for {
		fmt.Println("\n1. Add Order")
		fmt.Println("2. Update Order")
		fmt.Println("3. Delete Order")
		fmt.Println("4. View Orders")
		fmt.Println("5. Search Orders")
		fmt.Println("6. Exit")

		chooseStr := readInput("Choose and option:")
		choice, err := strconv.Atoi(chooseStr) //ASCII to integer

		if err != nil {
			fmt.Println("Invalid Input")
			continue
		}
		switch choice {
		case 1: //case 1 is for adding order
			orderType := readInput("Enter order type(buy/sell):")
			symbol := readInput("Enter the symbol:")
			priceStr := readInput("Enter the price:")
			price, err := strconv.ParseFloat(priceStr, 64)
			if err != nil {
				fmt.Println("Invalid price")
				continue
			}
			amountStr := readInput("Enter the amount:")
			amount, err := strconv.Atoi(amountStr)
			if err != nil {
				fmt.Println("Invalid amount")
				continue
			}
			order := Order{
				Type:   orderType,
				Symbol: symbol,
				Price:  price,
				Amount: amount,
			}
			exchange.AddOrder(order)
			fmt.Println("Order added successfully")

		// case 2 for order update
		case 2:
			orderID := readInput("Enter the order ID:")
			id, err := strconv.Atoi(orderID)
			if err != nil {
				fmt.Println("No order found")
				continue
			}
			orderType := readInput("Enter order type(buy/sell):")
			symbol := readInput("Enter the symbol:")
			priceStr := readInput("Enter the price:")

			price, err := strconv.ParseFloat(priceStr, 64)
			if err != nil {
				fmt.Println("Invalid price.")
				continue
			}
			amountStr := readInput("Enter new amount: ")
			amount, err := strconv.Atoi(amountStr)
			if err != nil {
				fmt.Println("Invalid amount.")
				continue
			}
			order := Order{
				Type:   orderType,
				Symbol: symbol,
				Price:  price,
				Amount: amount,
			}
			err = exchange.UpdateOrder(id, order)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Order updated successfully")
			}

			// for Delete Order
		case 3:
			orderID := readInput("Enter the order ID:")
			id, err := strconv.Atoi(orderID)
			if err != nil {
				fmt.Println("No order found")
				continue
			}
			err = exchange.DeleteOrder(id)
			if err != nil {
				fmt.Println(err)
			} else {
				fmt.Println("Order deleted successfully")
			}
			//    for view orders
		case 4:
			exchange.ViewOrders()

			// for search order
		case 5:
			symbol := readInput("Enter the symbol:")
			exchange.SearchOrders(symbol)

			// for exit
		case 6:
			fmt.Println("Exiting...")
			return

			// default
		default:
			fmt.Println("Invalid choice. Please choose a valid option.")

		}

	}
}
