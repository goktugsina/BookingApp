package main

import "fmt"

func main() {

	conferenceName := "Go Conference 2024"
	const conferenceTickets int = 50
	var remainingTickets int = 50

	fmt.Printf("conferenceName is %T, conferenceTickets is %T", conferenceName, conferenceTickets)
	fmt.Println("Welcome to %v booking application!", conferenceName)
	fmt.Println("Total Tickets Available:", conferenceTickets)
	fmt.Println("Remaining Tickets Available:", remainingTickets)

	// arrays in Go have fixed size, 0 based
	// var variableName = [size]dataType{}
	var bookings = [50]string{}

	var firstName string
	var lastName string
	var email string
	var userTickets int

	fmt.Print("Enter Your First Name: ")
	fmt.Scan(&firstName)

	fmt.Print("Enter Your Last Name: ")
	fmt.Scan(&lastName)

	fmt.Print("Enter Your email: ")
	fmt.Scan(&email)

	fmt.Print("Enter number of tickets: ")
	fmt.Scan(&userTickets)

	remainingTickets -= userTickets
	bookings[0] = firstName + " " + lastName

	fmt.Printf("The whole array: %v\n", bookings)
	fmt.Printf("The first value: %v\n", bookings[0])
	fmt.Printf("Type of bookings: %T\n", bookings)
	fmt.Printf("Array Length: %v", len(bookings))

	// slice - dynamic size, resized when needed
	var bookingsSlice []string // you create slice with empty square brackets
	// adding elements to slice, we dont use indexes
	bookingsSlice = append(bookingsSlice, firstName+" "+lastName)
	fmt.Printf("(these are all bookings) Slice: %v\n", bookingsSlice)
	fmt.Printf("Slice Type: %T\n", bookingsSlice)
	fmt.Printf("Slice Length: %v\n", len(bookingsSlice))

	fmt.Printf("Thank you %v %v for booking %v tickets. You will recieve a confirmation email at %v\n", firstName, lastName, userTickets, email)
	fmt.Printf("%v tickets remaining for %v", remainingTickets, conferenceName)

}
