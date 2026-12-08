package basics


import "fmt"


//  Type inference
var Version = 1

//  Multiple variable declaration
var (
    company  = "Google"
    language = "Golang"
    year     = 2026
)

// Zero-value initialization
var count int
var username string
var isActive bool

//  Function to demonstrate local variables
func LocalVariables() {
    // Short variable declaration
    age := 26

    // Multiple variable declaration
    a, b := 10, 20

    // Variable reassignment
    age = 27

    fmt.Println(age, a, b)
}

//  Demonstrate package-level scope
func DisplayGlobalVariables() {
    fmt.Println(AppName)
    fmt.Println(AppCreated)
    fmt.Println(company)
    fmt.Println(language)
    fmt.Println(year)
}

// Demonstrate zero values
func DisplayZeroValues() {
    fmt.Println(count)
    fmt.Println(username)
    fmt.Println(isActive)
}


// Variable shadowing
func VariableShadowing() {
    name := "Pavan"

    if true {
        name := "Kumar"
        fmt.Println("Inside block:", name)
    }

    fmt.Println("Outside block:", name)
}
