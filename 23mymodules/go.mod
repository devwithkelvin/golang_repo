module github.com/devwithkelvin/mymodules

go 1.26.8

require github.com/gorilla/mux v1.8.1

//indirect means that my code in my main file is not using this

//to use the github.com/gorilla.mux use the command go mod tidy