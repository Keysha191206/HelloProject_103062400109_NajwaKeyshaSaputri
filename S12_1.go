package main // ini adalah perubahan yang saya buat untuk tugas WGTIK

import (
	"fmt"
)

// Constant for maximum number of students
const nMAX int = 2022

// Student represents a student with a name, student ID, and GPA
type Student struct {
	Name string
	SID  string
	GPA  float64
}

// SortGPA sorts the array of students in ascending order by GPA using Selection Sort
func SortGPA(Mhs []Student, N int) {
	for pass := 0; pass < N-1; pass++ {
		idx := pass
		for i := pass + 1; i < N; i++ {
			if Mhs[i].GPA < Mhs[idx].GPA {
				idx = i
			}
		}
		// Swap the students
		temp := Mhs[pass]
		Mhs[pass] = Mhs[idx]
		Mhs[idx] = temp
	}
}

func main() {
	// Initialize an array of students
	var tabMhs = []Student{
		{Name: "Harith", SID: "113210689", GPA: 1.56},
		{Name: "Johnson", SID: "113212624", GPA: 3.19},
		{Name: "Kimmy", SID: "113211834", GPA: 1.32},
		{Name: "Chou", SID: "113212925", GPA: 3.68},
		{Name: "Grock", SID: "113210520", GPA: 1.45},
		{Name: "Lunox", SID: "113210223", GPA: 1.89},
		{Name: "Karrie", SID: "113212819", GPA: 1.05},
		{Name: "Aldous", SID: "113211273", GPA: 2.46},
		{Name: "Franco", SID: "113211643", GPA: 1.60},
		{Name: "Selena", SID: "113211992", GPA: 3.50},
	}

	// Print original array
	fmt.Println("Original Student List:")
	printStudents(tabMhs)

	// Sort students by GPA in ascending order
	SortGPA(tabMhs, len(tabMhs))

	// Print sorted array
	fmt.Println("\nSorted Student List by GPA (Ascending):")
	printStudents(tabMhs)
}

// Helper function to print student data in a tabular format
func printStudents(students []Student) {
	fmt.Printf("%-3s %-10s %-10s %-4s\n", "No", "Student ID", "Name", "GPA")
	for i, student := range students {
		fmt.Printf("%-3d %-10s %-10s %.2f\n", i+1, student.SID, student.Name, student.GPA)
	}
}
