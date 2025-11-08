package main

import (
	"bufio"
	"fmt"
	"github.com/fatih/color"
	"os"
	"strings"
)

type ratings struct {
	rating     int
	userName   string
	feedback   string
	quickWords []string
}

func (rating *ratings) userInput() {

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("enter your feedback: ")
	feedback, _ := reader.ReadString('\n')
	rating.feedback = strings.TrimSpace(feedback)

	fmt.Println("enter your rating :")
	fmt.Scanln(&rating.rating)

	rating.quickWords = []string{"Good", "Best", "Excellent"}

}

func (rating *ratings) getFeedback(feedback string) bool {

	words := strings.Split(feedback, " ")

	exists := false
	for _, word := range words {
		for _, quickWord := range rating.quickWords {
			if strings.EqualFold(word, quickWord) {
				exists = true
			}
		}
	}

	return exists
}

func (rating *ratings) printRatingStar(ratingStar int) {
	for i := 0; i < ratingStar; i++ {
		// color stars red for < 3, green otherwise
		if ratingStar < 3 {
			fmt.Print(color.RedString("* "))
		} else {
			fmt.Print(color.GreenString("* "))
		}
	}
	fmt.Println()
}

func main() {
	//color.Red("Hello, World!")
	//emoji := "hello world :partyBlob \nok okok "
	//color.Green(emoji)
	//num := 32
	//fmt.Println(num)
	//var num1 = 2.345
	//fmt.Println(num1)
	//fmt.Println("hello world" + " " + "welcome")
	//slice := []string{"3 star"}
	//fmt.Println(slice)
	//slice2 := make([]string, 1)
	//slice2[0] = "Good Driving"
	//fmt.Println(slice2)
	//comment = append(slice, slice2...)
	//fmt.Println(comment)
	//map1 := make(map[string]int)
	//fmt.Println(map1)
	//map1["one"] = 1
	//fmt.Println(map1)
	//fmt.Println(map1["one"])
	//fmt.Println(map1["one2"])
	//age, exists := map1["one3"]
	//if exists {
	//	color.Green("The age is %d", age)
	//} else {
	//	color.Red("The age is not present")
	//}
	//for key, value := range map1 {
	//	color.Green("The key is %s %d", key, value)
	//}

	//rating := 3
	//fmt.Println(rating)
	//comment := "Excellent"
	//fmt.Println(comment)

	rating := &ratings{}
	rating.userInput()

	rating.printRatingStar(rating.rating)

	exists := rating.getFeedback(rating.feedback)
	if exists {
		fmt.Println("Thanks for your feedback!")
	} else {
		fmt.Println("We will work on the feedback")
	}

	/*
		enter your feedback: good captain
		enter your rating :
		4
		* * * *
		Thanks for your feedback!
	*/

}
