package basics

import "time"

// global variable declaration
// scope will the be throughout the package
// exportable in other package as well
//package level variables are Initialization first.
var AppName string = "golang.practice"
//init are Initialization after the package level variables are Initialized
var AppCreated time.Time

func init() {
	AppCreated = time.Now()
}
