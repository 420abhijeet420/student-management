package main

import (
	"fmt"
)

type student_structure struct {
	Name string
	Roll_no int
	Marks float64
	Grade rune
}

var student_list []student_structure

func add_student(name string, roll_no int, marks float64){
	var grade rune
	if marks > 90 {
		grade = 'A'
	} else if marks > 80 {
		grade = 'B'
	} else {
		grade = 'C'
	}
	student_list = append(student_list, student_structure{
		Name: name,
		Roll_no: roll_no,
		Marks: marks,
		Grade: grade,
	})
}

func remove_student(roll_no int){
	
	for i:= 0; i<len(student_list); i++{
		if student_list[i].Roll_no==roll_no {
			fmt.Printf("Removed student %s", student_list[i].Name)
			student_list = append(student_list[:i], student_list[i+1:]...) //variadic expansion operator.
			return
		}
	}
}

func display_students(){
	for i:=0; i<len(student_list); i++ {
		fmt.Printf("Name: %s\n", student_list[i].Name)
		fmt.Printf("Roll Number: %d\n", student_list[i].Roll_no)
		fmt.Printf("Marks: %.2f\n", student_list[i].Marks)
		fmt.Printf("Grade: %c\n", student_list[i].Grade)
		
	}
}

func start() {
	

	for {
		fmt.Println("\n===== Student Manager =====")
		fmt.Println("1. Add Student")
		fmt.Println("2. Remove Student")
		fmt.Println("3. Display Students")
		fmt.Println("4. Exit")

		var choice int
		fmt.Print("Enter choice: ")
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			var name string
			var rollNo int
			var marks float64

			fmt.Print("Name: ")
			fmt.Scanln(&name)

			fmt.Print("Roll Number: ")
			fmt.Scanln(&rollNo)

			fmt.Print("Marks: ")
			fmt.Scanln(&marks)

			add_student(name, rollNo, marks)

		case 2:
			var rollNo int

			fmt.Print("Enter Roll Number: ")
			fmt.Scanln(&rollNo)

			remove_student(rollNo)

		case 3:
			display_students()

		case 4:
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid choice")
		}
	}
}


func main() {

	start()

}