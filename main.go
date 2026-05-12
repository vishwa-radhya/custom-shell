package main

import (
	"fmt"
	"bufio"
	"os"
	"strings"
	"slices"
	"log"
	"os/exec"
)

var builtins = [...]string{"exit","echo","type"}

func main() {
	reader := bufio.NewReader(os.Stdin)
	for{
		fmt.Print("$ ")
		line,err := reader.ReadString('\n');
		if err != nil{
			log.Fatal(err)
		}
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields)==0 {
			continue
		}
		command := fields[0]

		switch command{
		case "exit":
			return
		case "echo":
			fmt.Println(strings.Join(fields[1:]," "))
		case "type":
			type_command(fields[1:])
		default:
			handle_executable(fields)
		}
	}
}

func handle_executable(fields []string){
	execName := fields[0]
	if path,_ := exec.LookPath(execName); path!=""{
			command := exec.Command(fields[0],fields[1:]...)
			command.Stdout = os.Stdout
			command.Stderr = os.Stderr
			command.Run()
	}else{
		fmt.Printf("%s: command not found\n",execName)
	}
}

func type_command(args []string){
	if len(args)>0{
		for _,arg := range args{
			if slices.Contains(builtins[:],arg){
				fmt.Printf("%s is a shell builtin\n",arg)
			}else if path,_ := exec.LookPath(arg); path!= ""{
				fmt.Printf("%s is %s\n",arg,path)
			}else{
				fmt.Printf("%s: not found\n",arg)
			}
		}
	}
}