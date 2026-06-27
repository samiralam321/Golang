// Array
// name -> size -> type -> element

/*
package main

import "fmt"

func main() {
	nums := [5]int{10, 20, 20, 30, 40}
	fmt.Println(nums)

	// Accessing Element
	fmt.Println(nums[0])
	fmt.Println(nums[1])

	// Updating Element
	nums[2] = 99
	fmt.Println(nums)

	//Looping through Arrays
	for i := 0; i < len(nums); i++ {
		fmt.Println(nums[i])
	}

	// Range Loop : Most Common in GO
	for index, value := range nums {
		fmt.Println(index, value)
	}

	// Ignoring Index
	for _, value := range nums {
		fmt.Println(value)
	}
}

*/

// Problem 1 : Sum of Array

/*
nums := [5]int{1,2,3,4,5}

func arraySum(nums[5]int) int {
	sum := 0
	for_, value := range nums {
		sum += value
	}
	return sum
}
*/

// As array size is fixed so we need Slice
// A slice is a dynamic array (Array + Flexibility)

// Creating a Slice  [] -> No size is specified

/*
package main

import "fmt"

func main() {
	nums := []int{10, 20, 30} // dynamic array
	fmt.Println(len(nums))
	fmt.Println(nums)

	// append
	nums = append(nums, 40)
	nums = append(nums, 50)
	nums = append(nums, 60, 70, 80) // adding multi

	fmt.Println(nums)

	users := []string{}
	users = append(users, "Samir")
	users = append(users, "Rahul")
	users = append(users, "Aman")

	fmt.Println(users)

	// make() - used to create vector
	nums1 := make([]int, 5) // created a array of size 5 (each element initially assign to zero)
	fmt.Println(nums1)

	//+++++++++++++ slicing +++++++++++++++++++++
	list := []int{10, 20, 30, 40, 50}
	firstThree := list[:3]
	fmt.Println(firstThree)
	fmt.Println(list[:3])  // u can also write this
	fmt.Println(list[2:])  //last element
	fmt.Println(list[1:4]) // middle elements
}
*/

//++++++++++++++++++++++ MAP +++++++++++++++++++

/* Syntax
map[keyType] valueType
map[string]int
*/

//++++++++++++++++++++++++++++++++++++++++++++++

/*
package main

import "fmt"

func main() {
	ages := map[string]int{
		"Samir": 20,
		"Rahul": 21,
		"Aman":  19,
	}
	fmt.Println(ages)

	// create EMPTY Map
	result := make(map[string]int)
	fmt.Println(result)

	result["Samir"] = 20
	result["Sonu"] = 19
	result["Rohan"] = 21
	fmt.Println(result)

	fmt.Println(result["Samir"]) // access value

	//update values
	result["Samir"] = 21
	fmt.Println(ages)

	// Delete Values
	delete(result, "Rahul")
	fmt.Println(ages)

}
*/

// order is not guranteed cuase Go maps are unordered

//+++++++++++++++++++++++++ All Map Operation +++++++++++++++++++++++:

/*
package main

import "fmt"

func main() {
	// create an empty map
	ages := make(map[string]int)

	// add values
	ages["Samir"] = 20
	ages["Rahul"] = 21
	ages["Aman"] = 19

	fmt.Println("Initial Map : ")
	fmt.Println(ages)

	// access values
	fmt.Println("\nAge of Samir : ")
	fmt.Println(ages["Samir"])

	// update values
	ages["Samir"] = 22

	fmt.Println("\nAfter updates : ")
	fmt.Println(ages)

	// check key exists
	age, exists := ages["Rahul"]

	if exists {
		fmt.Println("\n Rahul Found")
		fmt.Println("Ages : ", age)
	} else {
		fmt.Println("Rahul Not Found")
	}

	// delete key
	delete(ages, "Aman")
	fmt.Println("\n After Delete : ")
	fmt.Println(ages)

	// length
	fmt.Println("\n Length : ")
	fmt.Println(len(ages))

	// loop through map
	fmt.Println("\n Looping Through Map : ")

	for key, value := range ages {
		fmt.Println(key, "->", value)
	}
}

*/
//+++++++++++++++++++ Map with int Key ++++++++++++++++++++

/*
package main
import "fmt"

func main(){
	students := map[int] string {
		101 : "Samir",
		102 : "Rahul",
		103 : "Aman",
	}
	fmt.Println(students)
	fmt.Println(students[101])
}


//+++++++++++++++++++++ Nested Map ++++++++++++++++++++++

users := map[string]map[string] string {
	"Samir" : {
		"City" : "Patna",
		"Role" : "Backend Dev",
	},

	"Rahul" : {
		"City" : "Delhi",
		"Role" : "Fronted Developer",
	},
}

fmt.Println(users["Samir"]["City"])    // output : Patna


//++++++++++++++++++ Real Backend Examples ++++++++++++++++++++

package main
import "fmt"

func main(){
	//fake database
	users := map[string] string {
		"samir@gmail.com" : "12345",
		"rahul@gmail.com" : "abcdef",
		"aman@gmail.com" : "hello123",
	}
	var email string
	var password string

	fmt.Println("Enter Email : ")
	fmt.Scan(&email)

	fmt.Println("Enter Password : ")
	fmt.Scan(&password)

	// check if user exist
	// if stored password exists in users - email
	storedPassword, exists := users[email]

	if !exists {
		fmt.Println("User Not Found")
		return
	}

	// check password
	if storedPassword == password {
		fmt.Println("Login Successful")
	} else {
		fmt.Println("Incorrect Password")
	}
}

*/
