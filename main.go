package main

import "fmt"

func main() {
    arr := [3]int{10, 20, 30}
    
    for i := 0; i < len(arr); i++ {
        fmt.Printf("arr[%d] = %d\n", i, arr[i])
    }
}