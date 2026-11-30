//go:build ignore

package main

// ============================================================================
// বিষয়: Struct Initialization (Zero Value, Named Literal, Constructor)
// ============================================================================
// (ক) কী এবং কেন:
// Positional literal (`User{"a", 1}`) এড়িয়ে সবসময় **named field literal**
// (`User{Name: "a", Age: 1}`) ব্যবহার করুন—এতে নতুন ফিল্ড যোগ করলেও কোড ভাঙে না।
//
// (গ) রান করার কমান্ড:
// go run 04_MAPS_AND_STRUCTS/07_Struct_Initialization.go
// ============================================================================

import "fmt"

type Connection struct {
	Addr    string
	Timeout int
}

func NewConnection(addr string) *Connection {
	return &Connection{
		Addr:    addr,
		Timeout: 30, // sensible default
	}
}

func main() {
	var zeroConn Connection
	conn := NewConnection("db.internal:5432")
	fmt.Printf("zero: %+v\n", zeroConn)
	fmt.Printf("custom: %+v\n", *conn)
}
