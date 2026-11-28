package Integration_test

import (
	"context"
	"fmt"
	_ "math/rand"
	"os"
	"runtime/pprof"
	"testing"
	"time"

	collections "github.com/malikhan-dev/zenql/collections/Thor/v2"
	"github.com/malikhan-dev/zenql/contracts/v2"
	"github.com/malikhan-dev/zenql/expressions/Sifu"
)

var items []ComplexObjectToSearch

func LoadLargeData() {
	randFlag := false
	for i := 0; i < 200000; i++ {

		if i < 100000 {
			items = append(items, ComplexObjectToSearch{
				Name: "christiano ronaldo",
				Flag: randFlag,
				Id:   i,
				Age:  i,
			})
		} else {
			items = append(items, ComplexObjectToSearch{
				Name: "Jane",
				Flag: randFlag,
				Id:   i,
				Age:  i,
			})
		}

		randFlag = !randFlag
	}
}

func init() {

	/*	contracts.DisableMemoryManagement()
	 */contracts.SetMaxAllocGuard(25000000)
	LoadLargeData()

}

func TestSifuTrueFalseAnd(t *testing.T) {

	expr := Sifu.Expr[ComplexObjectToSearch]()

	result := collections.From(&items).Where(
		expr.Prop("Flag").True().And(
			expr.Prop("Name").StrEq("Jane"),
		).Predicate(),
	).Take(1).Update(expr.Prop("Name").StrApp(" Updated").Predicate()).Collect()

	if len(result) > 20 {
		t.Errorf("Expected 20, got %d", len(result))
	}

	test := collections.From(&result).Any(func(search ComplexObjectToSearch) bool {
		return !search.Flag
	}).Assert()

	if test {
		t.Errorf("Expected false, got true")
	}

	result2 := collections.From(&items).Where(

		expr.Prop("Flag").True().And(
			expr.Prop("Name").StrEq("Jane").And(
				expr.Prop("Name").StrEq("Jack"),
			)).Predicate(),
	).Take(20).Update(expr.Prop("Name").StrApp(" Updated").Predicate()).Collect()

	if len(result2) > 0 {
		t.Errorf("Expected 0, got %d", len(result2))
	}
}

func BenchmarkQueryEngineWithSifu(b *testing.B) {

	f, err := os.Create("cpu.pprof")

	if err != nil {
		panic(err)
	}

	defer f.Close()

	if err := pprof.StartCPUProfile(f); err != nil {
		panic(err)
	}

	defer pprof.StopCPUProfile()

	b.ResetTimer()

	expr := Sifu.Expr[ComplexObjectToSearch]()

	query1 := expr.Prop("Name").StrEq("Jane").And(expr.Prop("Flag").True()).Predicate()

	query2 := expr.Prop("Name").StrEqNot("Jane").Or(expr.Prop("Flag").False()).Predicate()

	for i := 0; i < b.N; i++ {

		result := collections.From(&items).Where(query1).Collect()

		result2 := collections.From(&result).Any(query2).Assert()

		if result2 {
			b.Error("result should be false")
		}

	}

}

func TestGroupByNewWithSifu(t *testing.T) {

	expr := Sifu.Expr[ComplexObjectToSearch]()

	res :=
		collections.Group[bool, ComplexObjectToSearch](
			collections.From(&items).Where(
				expr.Prop("Age").NumBigger(20).Predicate()).
				Update(expr.Prop("Age").SetInt(65).Predicate()),
			Sifu.KeyAs[ComplexObjectToSearch, bool](expr.Prop("Flag")).Predicate(),
		).Collect()

	if res.Items[false][1].Id != 24 {
		t.Error("Expected 24,")
	}
	if res.Items[true][1].Id != 23 {
		t.Error("Expected 23,")
	}

}

func TestValidFilterWithSifu(t *testing.T) {

	var students []Student

	students = append(students, Student{
		Name:     "Jane",
		Age:      20,
		Id:       1,
		Pressent: true,
	})

	students = append(students, Student{
		Name:     "John",
		Age:      22,
		Id:       2,
		Pressent: false,
	})

	expr := Sifu.Expr[Student]()

	results := collections.From(&students).Where(expr.Prop("Name").StrEq("Jane").And(expr.Prop("Pressent").False()).Predicate()).Collect()

	if len(results) > 0 {
		t.Error("result should be empty")
	}

	result2 := collections.From(&students).Any(expr.Prop("Name").StrEq("Jane").And(expr.Prop("Pressent").True()).Predicate()).Assert()

	if !result2 {
		t.Error("student should exists")
	}

	GroupResult := collections.Group[bool, Student](collections.From(&students).Where(expr.Prop("Age").NumBigger(0).Predicate()), func(student Student) bool {
		return student.Pressent
	}).Collect()

	if len(GroupResult.Items) != 2 {
		t.Error("Group Failed")
	}

	if len(GroupResult.Items[true]) != 1 {
		t.Error("Group Failed")
	}

	if len(GroupResult.Items[false]) != 1 {
		t.Error("Group Failed")
	}

	var jane = GroupResult.Items[true][0]

	if jane.Name != "Jane" {
		t.Error("Group Failed")
	}

	var john = GroupResult.Items[false][0]

	if john.Name != "John" {
		t.Error("Group Failed")
	}
}

func TestNestedSearch_Thor_WithSifu(t *testing.T) {

	var UserList []User

	UserList = append(UserList, User{
		Name: "jane",
		Id:   1,
		Addr: []Address{
			{
				City:  "London",
				State: "London",
			},
			{
				City: "Paris",
			},
			{
				City: "NYC",
			},
		},
	})

	UserList = append(UserList, User{
		Name: "max",
		Id:   4,
		Addr: []Address{
			{
				City: "London",
				Id:   1,
				Flag: true,
			},
			{
				City: "Karaj",
				Id:   2,
				Flag: false,
			},
			{
				City: "NYC",
				Id:   3,
				Flag: true,
			},
		},
	})

	UserList = append(UserList, User{
		Name: "martin",
		Id:   1,
		Addr: []Address{
			{
				City: "Los Angeles",
				Id:   5,
				Flag: true,
			},
			{
				City: "Karaj",
				Id:   7,
				Flag: false,
			},
		},
	})

	userExpr := Sifu.Expr[User]()

	addrExpr := Sifu.Expr[Address]()

	res := collections.From(&UserList).Where(
		userExpr.Prop("Addr").Any(
			addrExpr.Prop("City").StrEq("Karaj"),
		).Predicate(),
	).Collect()

	if res[0].Name != "max" {
		t.Errorf("Expected,max, got %s", res[0].Name)
	}
	if res[1].Name != "martin" {
		t.Errorf("Expected,martin, got %s", res[1].Name)
	}

}

func TestWhereAnySifu(t *testing.T) {
	var UserList []User

	UserList = append(UserList, User{
		Name: "jane",
		Id:   1,
		Addr: []Address{
			{
				City: "London",
				Id:   1,
				Flag: true,
			},
			{
				City: "Paris",
				Id:   2,
				Flag: false,
			},
			{
				City: "NYC",
				Id:   3,
				Flag: true,
			},
		},
	})

	UserList = append(UserList, User{
		Name: "max",
		Id:   2,
		Addr: []Address{
			{
				City: "London",
				Id:   1,
				Flag: true,
			},
			{
				City: "Karaj",
				Id:   2,
				Flag: false,
			},
			{
				City: "NYC",
				Id:   3,
				Flag: true,
			},
		},
	})

	UserList = append(UserList, User{
		Name: "mat",
		Id:   3,
		Addr: []Address{
			{
				City: "Los Angeles",
				Id:   5,
				Flag: true,
			},
			{
				City: "Karaj",
				Id:   7,
				Flag: false,
			},
		},
	})

	UserList = append(UserList, User{
		Name: "Wade",
		Id:   4,
		Addr: []Address{
			{
				City: "Los Angeles",
				Id:   5,
				Flag: true,
			},
			{
				City: "Karaj",
				Id:   7,
				Flag: false,
			},
		},
	})

	UserList = append(UserList, User{
		Name: "Wade",
		Id:   5,
		Addr: []Address{
			{
				City: "Los Angeles",
				Id:   5,
				Flag: true,
			},
			{
				City: "Karaj",
				Id:   7,
				Flag: false,
			},
		},
	})

	expr := Sifu.Expr[User]()

	mat := collections.From(&UserList).Where(
		expr.Prop("Id").NumSmaller(5).Predicate(),
	).Where(
		expr.Prop("Username").StrEq("mat").Predicate(),
	).Collect()

	if len(mat) <= 0 {
		t.Error("Find Failed")
	}
	assertion2 := collections.From(&UserList).Where(expr.Prop("Id").NumSmaller(5).Predicate()).Any(expr.Prop("Name").StrEq("Wade").Predicate()).Assert()

	if !assertion2 {
		t.Error("Wade should exists")
	}
}

func TestOpFusionWithSifu(t *testing.T) {

	type Person struct {
		Name       string
		LastName   string
		Identifier int
		Mail       string
		Active     bool
	}
	var personList []Person

	active := false
	for i := 0; i <= 20; i++ {
		personList = append(personList, Person{
			Name:       "Jane",
			LastName:   "Jane",
			Identifier: i,
			Active:     active,
		})
		active = !active
	}

	fmt.Println(personList)

	expr := Sifu.Expr[Person]()

	groupped := collections.Group[bool, Person](
		collections.From(&personList).Where(expr.Prop("Identifier").NumBigger(0).Predicate()), Sifu.KeyAs[Person, bool](expr.Prop("Active")).Predicate(),
	).Collect()

	if groupped.Items[false][3].Identifier != 8 {
		t.Errorf("expected 8, got %d", groupped.Items[false][3].Identifier)
	}

	if groupped.Items[true][1].Identifier != 3 {
		t.Errorf("expected 3, got %d", groupped.Items[true][1].Identifier)
	}

	groupped3 := collections.From(&personList).
		WhereEx(expr.Prop("Identifier").NumBigger(0)).
		SortEx(expr.Prop("Identifier").Less(), false).
		GroupEx[bool](Sifu.KeyAs[Person, bool](expr.Prop("Active"))).
		Collect()

	if groupped3.Items[false][3].Identifier != 8 {
		t.Errorf("expected 8, got %d", groupped3.Items[false][3].Identifier)
	}

	if groupped3.Items[true][1].Identifier != 3 {
		t.Errorf("expected 3, got %d", groupped3.Items[true][1].Identifier)
	}
}

func TestFuseAnyWithSifu(t *testing.T) {

	type Addr struct {
		City string
	}
	type Person struct {
		Name       string
		LastName   string
		Identifier int
		Mail       string
		Active     bool
		Address    []Addr
	}
	var personList []Person

	personList = append(personList, Person{
		Name:       "Jane",
		LastName:   "Doe",
		Identifier: 1,
		Address: []Addr{
			{
				City: "Los Angeles",
			},
			{
				City: "Washington",
			},
		},
		Active: true,
	})

	personList = append(personList, Person{
		Name:       "Mark",
		LastName:   "Shepard",
		Identifier: 2,
		Address: []Addr{
			{
				City: "NYC",
			},
			{
				City: "LA",
			},
		},
		Active: true,
	})

	expr := Sifu.Expr[Person]()
	addrExpr := Sifu.Expr[Addr]()

	assert1 := collections.From(&personList).Where(expr.Prop("Address").Any(
		addrExpr.Prop("City").StrEq("NYC")).Predicate(),
	).Where(
		expr.Prop("Name").StrEq("Mark").Predicate(),
	).Collect()

	assert2 := collections.From(&personList).Where(expr.Prop("Address").Any(
		addrExpr.Prop("City").StrEq("NYC")).Predicate(),
	).Any(
		expr.Prop("Name").StrEq("Mark").Predicate(),
	).Assert()

	if len(assert1) <= 0 {
		t.Error("Find Failed")
	}

	if !assert2 {
		t.Error("Find Failed")
	}

}

func TestProject1WithSifu(t *testing.T) {

	type Addr struct {
		City string
	}
	type Person struct {
		Name       string
		LastName   string
		Identifier int
		Mail       string
		Active     bool
		Address    []Addr
	}
	var personList []Person

	type SysUser struct {
		FName   string
		LName   string
		Id      int
		Email   string
		Enabled bool
		Address string
	}

	personList = append(personList, Person{
		Name:       "Jane",
		LastName:   "Doe",
		Identifier: 1,
		Address: []Addr{
			{
				City: "Los Angeles",
			},
			{
				City: "Washington",
			},
		},
		Active: true,
	})

	personList = append(personList, Person{
		Name:       "Mark",
		LastName:   "Shepard",
		Identifier: 2,
		Address: []Addr{
			{
				City: "NYC",
			},
			{
				City: "LA",
			},
		},
		Active: true,
	})

	var newUsers []SysUser

	MapPersonToSysUser := func(person Person) SysUser {

		user := SysUser{
			FName:   person.Name,
			LName:   person.LastName,
			Id:      person.Identifier,
			Email:   person.Mail,
			Enabled: person.Active,
		}
		if len(person.Address) > 0 {
			user.Address = fmt.Sprintf("%s mapped", person.Address[0].City)
		}

		return user

	}

	expr := Sifu.Expr[Person]()
	newUsers = collections.Project[Person, SysUser](
		collections.From(&personList).Where(expr.Prop("Identifier").NumBigger(0).Predicate()),
		MapPersonToSysUser,
	)

	if newUsers[0].FName != "Jane" || newUsers[1].FName != "Mark" {
		t.Error("Projection Failed")
	}
}

func TestTakeOperatorWithSifu(t *testing.T) {
	var numbers []int
	for i := 1; i <= 10; i++ {
		numbers = append(numbers, i)
	}

	result := collections.From(&numbers).Take(5).Collect()
	if len(result) != 5 {
		t.Errorf("Expected 5 items, got %d", len(result))
	}
	if result[4] != 5 {
		t.Errorf("Expected last item to be 5, got %d", result[4])
	}

	result2 := collections.From(&numbers).Where(func(n int) bool {
		return n%2 == 0
	}).Take(2).Collect()

	if len(result2) != 2 {
		t.Errorf("Expected 2 even items, got %d", len(result2))
	}
	if result2[0] != 2 || result2[1] != 4 {
		t.Errorf("Expected [2, 4], got %v", result2)
	}
}

func TestTakeEdgeCasesWithSifu(t *testing.T) {

	var numbers []int

	for i := 1; i <= 10; i++ {
		numbers = append(numbers, i)
	}

	resultZero := collections.From(&numbers).Take(0).Collect()
	if len(resultZero) != 0 {
		t.Errorf("Expected 0 items for Take(0), got %d", len(resultZero))
	}

	resultOverflow := collections.From(&numbers).Take(100).Collect()
	if len(resultOverflow) != 10 {
		t.Errorf("Expected 10 items when taking more than available, got %d", len(resultOverflow))
	}

	resultFiltered := collections.From(&numbers).Where(func(n int) bool {
		return n%2 != 0
	}).Take(3).Collect()

	/*UnSupported, needs stuff like divide and etc */

	if len(resultFiltered) != 3 {
		t.Errorf("Expected 3 items, got %d", len(resultFiltered))
	}
	if resultFiltered[0] != 1 || resultFiltered[1] != 3 || resultFiltered[2] != 5 {
		t.Errorf("Expected [1, 3, 5], got %v", resultFiltered)
	}
}

func TestGroupComprehensiveWithSifu(t *testing.T) {

	var employees []Employee
	employees = append(employees,
		Employee{Name: "Alice", Department: "IT", Age: 30},
		Employee{Name: "Bob", Department: "HR", Age: 25},
		Employee{Name: "Charlie", Department: "IT", Age: 35},
		Employee{Name: "David", Department: "HR", Age: 40},
		Employee{Name: "Eve", Department: "IT", Age: 28},
	)

	grouped := collections.Group[string, Employee](
		collections.From(&employees),
		func(e Employee) string { return e.Department },
	).Collect()

	if len(grouped.Items) != 2 {
		t.Errorf("Expected 2 departments, got %d", len(grouped.Items))
	}
	if len(grouped.Items["IT"]) != 3 {
		t.Errorf("Expected 3 employees in IT, got %d", len(grouped.Items["IT"]))
	}
	if len(grouped.Items["HR"]) != 2 {
		t.Errorf("Expected 2 employees in HR, got %d", len(grouped.Items["HR"]))
	}

	expr := Sifu.Expr[Employee]()
	groupedFiltered := collections.Group[string, Employee](
		collections.From(&employees).Where(expr.Prop("Age").NumBigger(28).Predicate()),
		func(e Employee) string { return e.Department },
	).Collect()

	if len(groupedFiltered.Items["IT"]) != 2 {
		t.Errorf("Expected 2 filtered employees in IT, got %d", len(groupedFiltered.Items["IT"]))
	}
	if len(groupedFiltered.Items["HR"]) != 1 {
		t.Errorf("Expected 1 filtered employee in HR, got %d", len(groupedFiltered.Items["HR"]))
	}

	var emptySlice []Employee
	groupedEmpty := collections.Group[string, Employee](
		collections.From(&emptySlice),
		func(e Employee) string { return e.Department },
	).Collect()

	if len(groupedEmpty.Items) != 0 {
		t.Errorf("Expected 0 groups for empty slice, got %d", len(groupedEmpty.Items))
	}
}

func TestProjectTakeWithSifu(t *testing.T) {
	type Employee struct {
		Name       string
		Department string
		Age        int
	}

	var employees []Employee
	employees = append(employees,
		Employee{Name: "Alice", Department: "IT", Age: 30},
		Employee{Name: "Bob", Department: "HR", Age: 25},
		Employee{Name: "Charlie", Department: "IT", Age: 35},
		Employee{Name: "David", Department: "HR", Age: 40},
		Employee{Name: "Eve", Department: "IT", Age: 28},
	)

	type InternalEmp struct {
		FullName string
		Dep      string
	}

	result := collections.Project[Employee, InternalEmp](
		collections.From(&employees).Take(2),
		func(e Employee) InternalEmp {
			return InternalEmp{
				FullName: e.Name,
				Dep:      e.Department,
			}
		},
	)

	if len(result) != 2 {
		t.Errorf("Expected 2 items, got %d", len(result))
	}

	result2 := collections.Project[Employee, InternalEmp](
		collections.From(&employees),
		func(e Employee) InternalEmp {
			return InternalEmp{
				FullName: e.Name,
				Dep:      e.Department,
			}
		},
	)

	if len(result2) != 5 {
		t.Errorf("Expected 2 items, got %d", len(result))
	}
}

func TestProjectTakeSkipWithSifu(t *testing.T) {
	type Employee struct {
		Name       string
		Department string
		Age        int
	}

	var employees []Employee
	employees = append(employees,
		Employee{Name: "Alice", Department: "IT", Age: 30},
		Employee{Name: "Bob", Department: "HR", Age: 25},
		Employee{Name: "Charlie", Department: "IT", Age: 35},
		Employee{Name: "David", Department: "HR", Age: 40},
		Employee{Name: "Eve", Department: "IT", Age: 28},
	)

	type InternalEmp struct {
		FullName string
		Dep      string
	}

	result := collections.Project[Employee, InternalEmp](
		collections.From(&employees).Skip(2).Take(1),
		func(e Employee) InternalEmp {
			return InternalEmp{
				FullName: e.Name,
				Dep:      e.Department,
			}
		},
	)

	if len(result) != 1 {
		t.Errorf("Expected 1 items, got %d", len(result))
	}

	if result[0].FullName != "Charlie" {
		t.Errorf("Expected Charlie, got %s", result[0].FullName)
	}

	if result[0].Dep != "IT" {
		t.Errorf("Expected IT, got %s", result[0].Dep)
	}

	result2 := collections.Project[Employee, InternalEmp](
		collections.From(&employees).Skip(4),
		func(e Employee) InternalEmp {
			return InternalEmp{
				FullName: e.Name,
				Dep:      e.Department,
			}
		},
	)

	if len(result2) != 1 {
		t.Errorf("Expected 1 items, got %d", len(result))
	}

	if result2[0].FullName != "Eve" {
		t.Errorf("Expected Eve, got %s", result2[0].FullName)
	}

}

func TestProjectTakeSkipFilterWithSifu(t *testing.T) {
	type Employee struct {
		Name       string
		Department string
		Age        int
	}

	var employees []Employee
	employees = append(employees,
		Employee{Name: "Alice", Department: "IT", Age: 30},
		Employee{Name: "Bob", Department: "HR", Age: 25},
		Employee{Name: "Charlie", Department: "IT", Age: 35},
		Employee{Name: "David", Department: "HR", Age: 40},
		Employee{Name: "Eve", Department: "IT", Age: 28},
	)

	var expr *Sifu.TypeExpression[Employee]

	expr = Sifu.Expr[Employee]()

	result := collections.Project[Employee, InternalEmp](
		collections.From(&employees).Where(expr.Prop("Department").StrEq("IT").Predicate()).Skip(1).Take(1),
		func(e Employee) InternalEmp {
			return InternalEmp{
				FullName: e.Name,
				Dep:      e.Department,
			}
		},
	)

	if len(result) != 1 {
		t.Errorf("Expected 1 items, got %d", len(result))
	}

	if result[0].FullName != "Charlie" {
		t.Errorf("Expected Charlie, got %s", result[0].FullName)
	}

	if result[0].Dep != "IT" {
		t.Errorf("Expected IT, got %s", result[0].Dep)
	}

	result2 := collections.Project[Employee, InternalEmp](
		collections.From(&employees).Where(expr.Prop("Department").StrEq("HR").Predicate()).Skip(1),
		func(e Employee) InternalEmp {
			return InternalEmp{
				FullName: e.Name,
				Dep:      e.Department,
			}
		},
	)

	if len(result2) != 1 {
		t.Errorf("Expected 1 items, got %d", len(result))
	}

	if result2[0].FullName != "David" {
		t.Errorf("Expected David, got %s", result2[0].FullName)
	}

}

func TestCollectTakeSkipFilterWithSifu(t *testing.T) {
	type Employee struct {
		Name       string
		Department string
		Age        int
	}

	var employees []Employee
	employees = append(employees,
		Employee{Name: "Alice", Department: "IT", Age: 30},
		Employee{Name: "Bob", Department: "HR", Age: 25},
		Employee{Name: "Charlie", Department: "IT", Age: 35},
		Employee{Name: "David", Department: "HR", Age: 40},
		Employee{Name: "Eve", Department: "IT", Age: 28},
	)

	expr := Sifu.Expr[Employee]()

	result := collections.From(&employees).Where(expr.Prop("Department").StrEq("IT").Predicate()).Take(1).Skip(1).Collect()

	if len(result) != 1 {
		t.Errorf("Expected 1 items, got %d", len(result))
	}

	if result[0].Name != "Charlie" {
		t.Errorf("Expected Charlie, got %s", result[0].Name)
	}

	if result[0].Department != "IT" {
		t.Errorf("Expected IT, got %s", result[0].Department)
	}

	result2 := collections.From(&employees).Where(expr.Prop("Department").StrEq("HR").Predicate()).Skip(1).Collect()

	if len(result2) != 1 {
		t.Errorf("Expected 1 items, got %d", len(result))
	}

	if result2[0].Name != "David" {
		t.Errorf("Expected David, got %s", result2[0].Name)
	}

}

func TestGroupFilterTakeSkipWithSifu(t *testing.T) {

	var students []Student

	students = append(students, Student{
		Name:     "Jane",
		Age:      20,
		Id:       1,
		Pressent: true,
	})

	students = append(students, Student{
		Name:     "John",
		Age:      22,
		Id:       2,
		Pressent: false,
	})

	students = append(students, Student{
		Name:     "Marry",
		Age:      22,
		Id:       3,
		Pressent: false,
	})

	students = append(students, Student{
		Name:     "Josh",
		Age:      22,
		Id:       3,
		Pressent: true,
	})

	expr := Sifu.Expr[Student]()
	GroupResult := collections.Group[bool, Student](collections.From(&students).Skip(2).Take(2).Where(expr.Prop("Age").NumBigger(0).Predicate()), Sifu.KeyAs[Student, bool](expr.Prop("Pressent")).Predicate()).Collect()

	if GroupResult.Items[true][0].Name != "Josh" {
		t.Error("Expected Josh, got ", GroupResult.Items[true][0].Name)
	}

	if GroupResult.Items[false][0].Name != "Marry" {
		t.Error("Expected Marry, got ", GroupResult.Items[false][0].Name)
	}

}

func TestUpdate2WithSifu(t *testing.T) {

	var CityList []city

	CityList = append(CityList, city{
		Name:   "Karaj",
		Id:     1,
		Active: true,
	})

	CityList = append(CityList, city{
		Name:   "Chaloos",
		Id:     2,
		Active: false,
	})

	CityList = append(CityList, city{
		Name:   "Tehran",
		Id:     3,
		Active: true,
	})

	CityList = append(CityList, city{
		Name:   "Isfahan",
		Id:     4,
		Active: true,
	})

	CityList = append(CityList, city{
		Name:   "Shiraz",
		Id:     5,
		Active: false,
	})

	expr := Sifu.Expr[city]()
	result := collections.From(&CityList).Where(expr.Prop("Active").False().Predicate()).Skip(1).Take(1).
		Update(expr.Prop("Name").StrApp(" Deactivated").Predicate()).Collect()

	if len(result) != 1 {

		t.Errorf("Expected 1, got %d", len(result))

	}
	if result[0].Id != 5 {

		t.Errorf("Expected 5, got %d", result[0].Id)

	}

}

func TestFindParentNodeWithSifu(t *testing.T) {

	users := []User{
		{
			Name: "Ali",
			Age:  52,
			Id:   1,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 0,
		},
		{
			Name: "Ahmad",
			Age:  52,
			Id:   184,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 0,
		},
		{
			Name: "Reza",
			Age:  28,
			Id:   2,
			Addr: []Address{
				{City: "Karaj", Street: "Azadi", No: 8},
			},
			ParentId: 1,
		},
		{
			Name: "Dariush",
			Age:  52,
			Id:   185,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 184,
		},
		{
			Name: "Sara",
			Age:  24,
			Id:   3,
			Addr: []Address{
				{City: "Shiraz", Street: "Chamran", No: 21},
			},
			ParentId: 1,
		},
		{
			Name: "Darvish",
			Age:  52,
			Id:   186,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 184,
		},
		{
			Name: "Mina",
			Age:  31,
			Id:   4,
			Addr: []Address{
				{City: "Qom", Street: "Imam", No: 5},
			},
			ParentId: 0,
		},
		{
			Name: "Hossein",
			Age:  40,
			Id:   5,
			Addr: []Address{
				{City: "Mashhad", Street: "Sajjad", No: 18},
			},
			ParentId: 4,
		},
		{
			Name: "Niloofar",
			Age:  22,
			Id:   6,
			Addr: []Address{
				{City: "Isfahan", Street: "HashtBehesht", No: 33},
			},
			ParentId: 0,
		},
		{
			Name: "Amir",
			Age:  35,
			Id:   7,
			Addr: []Address{
				{City: "Qom", Street: "Bahonar", No: 9},
			},
			ParentId: 5,
		},
		{
			Name: "Fatemeh",
			Age:  27,
			Id:   8,
			Addr: []Address{
				{City: "Tehran", Street: "Kianpars", No: 44},
			},
			ParentId: 0,
		},
		{
			Name: "Mehdi",
			Age:  19,
			Id:   9,
			Addr: []Address{
				{City: "Tehran", Street: "Golha", No: 14},
			},
			ParentId: 8,
		},
		{
			Name: "Zahra",
			Age:  45,
			Id:   10,
			Addr: []Address{
				{City: "Tehran", Street: "Danesh", No: 2},
			},
			ParentId: 0,
		},
	}

	userExpr := Sifu.Expr[User]()
	addrExpr := Sifu.Expr[Address]()
	targetNode := collections.From(&users).WhereEx(userExpr.Prop("Addr").Any(
		addrExpr.Prop("City").StrEq("Tehran"))).FindParentNode(userExpr.Prop("Id").NumEq(9).Predicate(),
		userExpr.Prop("ParentId").LinkEq("Id").Predicate())

	if targetNode.Id != 8 {
		t.Errorf("Expected 8, got %d", targetNode.Id)
	}

	targetNode2 := collections.From(&users).WhereEx(userExpr.Prop("Addr").Any(
		addrExpr.Prop("City").StrEq("Zanjan"))).FindParentNode(userExpr.Prop("Id").NumEq(9).Predicate(),
		userExpr.Prop("ParentId").LinkEq("Id").Predicate())

	if targetNode2.Id > 0 {
		t.Errorf("Expected 0, got %d", targetNode2.Id)
	}

	targetNode3 := collections.From(&users).WhereEx(userExpr.Prop("Addr").Any(
		addrExpr.Prop("City").StrEq("Tehran"))).FindParentNode(userExpr.Prop("Id").NumEq(1345).Predicate(),
		userExpr.Prop("ParentId").LinkEq("Id").Predicate())

	if targetNode3.Id > 0 {
		t.Errorf("Expected 0, got %d", targetNode3.Id)
	}

	targetNode4 :=
		collections.From(&users).WhereEx(
			userExpr.Prop("Addr").Any(addrExpr.Prop("City").StrEq("Qom")),
		).FindParentNode(
			userExpr.Prop("Id").NumEq(7).Predicate(),
			userExpr.Prop("ParentId").LinkEq("Id").Predicate(),
		)

	if targetNode4.Id > 0 {
		t.Errorf("Expected 0, got %d", targetNode4.Id)
	}

}

func TestFindRootNodeWithSifu(t *testing.T) {

	Users := []User{
		{
			Name: "Ali",
			Age:  52,
			Id:   1,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 0,
		},
		{
			Name: "Ahmad",
			Age:  52,
			Id:   184,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 0,
		},
		{
			Name: "Reza",
			Age:  28,
			Id:   2,
			Addr: []Address{
				{City: "Karaj", Street: "Azadi", No: 8},
			},
			ParentId: 1,
		},
		{
			Name: "Dariush",
			Age:  52,
			Id:   185,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 184,
		},
		{
			Name: "Sara",
			Age:  24,
			Id:   3,
			Addr: []Address{
				{City: "Shiraz", Street: "Chamran", No: 21},
			},
			ParentId: 1,
		},
		{
			Name: "Darvish",
			Age:  52,
			Id:   186,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 184,
		},
		{
			Name: "Mina",
			Age:  31,
			Id:   4,
			Addr: []Address{
				{City: "Qom", Street: "Imam", No: 5},
			},
			ParentId: 0,
		},
		{
			Name: "Hossein",
			Age:  40,
			Id:   5,
			Addr: []Address{
				{City: "Mashhad", Street: "Sajjad", No: 18},
			},
			ParentId: 4,
		},
		{
			Name: "Niloofar",
			Age:  22,
			Id:   6,
			Addr: []Address{
				{City: "Isfahan", Street: "HashtBehesht", No: 33},
			},
			ParentId: 0,
		},
		{
			Name: "Amir",
			Age:  35,
			Id:   7,
			Addr: []Address{
				{City: "Qom", Street: "Bahonar", No: 9},
			},
			ParentId: 5,
		},
		{
			Name: "Fatemeh",
			Age:  27,
			Id:   8,
			Addr: []Address{
				{City: "Tehran", Street: "Kianpars", No: 44},
			},
			ParentId: 0,
		},
		{
			Name: "Mehdi",
			Age:  19,
			Id:   9,
			Addr: []Address{
				{City: "Tehran", Street: "Golha", No: 14},
			},
			ParentId: 8,
		},
		{
			Name: "Zahra",
			Age:  45,
			Id:   10,
			Addr: []Address{
				{City: "Tehran", Street: "Danesh", No: 2},
			},
			ParentId: 0,
		},
	}

	userExpr := Sifu.Expr[User]()

	addrExpr := Sifu.Expr[Address]()

	targetNode1 := collections.From(&Users).WhereEx(

		userExpr.Prop("Addr").Any(

			addrExpr.Prop("City").StrEq("Qom").Or(addrExpr.Prop("City").StrEq("Mashhad")),
		),
	).FindRootNode(

		userExpr.Prop("Id").NumEq(7).Predicate(),

		userExpr.Prop("ParentId").LinkEq("Id").Predicate(),

		userExpr.Prop("Id").Less().Predicate(),
	)

	if targetNode1.Id != 4 {
		t.Errorf("Expected 4, got %d", targetNode1.Id)
	}

	targetNode2 := collections.From(&Users).Where(userExpr.Prop("Addr").Any(userExpr.Prop("City").StrEq("LA")).Predicate()).
		FindRootNode(userExpr.Prop("Id").NumEq(7).Predicate(),

			userExpr.Prop("ParentId").LinkEq("Id").Predicate(),

			userExpr.Prop("Id").Less().Predicate())

	if targetNode2.Id != 0 {
		t.Errorf("Expected 0, got %d", targetNode2.Id)
	}

	targetNode3 := collections.From(&Users).Where(
		userExpr.Prop("Addr").Any(
			addrExpr.Prop("City").StrEq("Qom").Or(addrExpr.Prop("City").StrEq("Mashhad")),
		).Predicate(),
	).FindRootNode(
		userExpr.Prop("Id").NumEq(4).Predicate(),
		userExpr.Prop("ParentId").LinkEq("Id").Predicate(),
		userExpr.Prop("Id").Less().Predicate())

	if targetNode3.Id != 4 {
		t.Errorf("Expected 4, got %d", targetNode3.Id)
	}

	targetNode4 := collections.From(&Users).Where(
		userExpr.Prop("Addr").Any(
			addrExpr.Prop("City").StrIn([]string{"Qom", "Mashhad"}),
		).Predicate(),
	).FindRootNode(
		userExpr.Prop("Id").NumEq(18610).Predicate(),
		userExpr.Prop("ParentId").LinkEq("Id").Predicate(),
		userExpr.Prop("Id").Less().Predicate())

	if targetNode4.Id != 0 {
		t.Errorf("Expected 4, got %d", targetNode4.Id)
	}

	ctx, cancel := context.WithCancel(context.Background())

	targetNode5 := collections.From(&Users).Where(
		userExpr.Prop("Addr").Any(
			addrExpr.Prop("City").StrIn([]string{"Qom", "Mashhad"}),
		).Predicate(),
	).TraverseRootNode(
		userExpr.Prop("Id").NumEq(7).Predicate(),
		userExpr.Prop("ParentId").LinkEq("Id").Predicate(),
		userExpr.Prop("Id").Less().Predicate(),
		ctx,
	)

	firstItemChecked := false

	for v := range targetNode5 {

		if !firstItemChecked {
			firstItemChecked = true
			if v.Id != 5 {
				t.Errorf("Expected 5, got %d", v.Id)
			}
		} else {
			if v.Id != 4 {
				t.Errorf("Expected 4, got %d", v.Id)
			}
		}
		time.Sleep(time.Millisecond * 500)

		fmt.Println(v)
		/*cancel()
		break*/
	}

	defer cancel()

}

func TestSetStr(t *testing.T) {

	expr := Sifu.Expr[ComplexObjectToSearch]()

	updatedResult := collections.From(&items).Where(expr.Prop("Id").NumEq(55).Predicate()).Update(expr.Prop("Name").SetString("mohammad").Predicate()).Collect()

	if updatedResult[0].Name != "mohammad" {
		t.Errorf("Expected mohammad, got %s", updatedResult[0].Name)
	}
}

func TestUpdateAppStruct(t *testing.T) {

	Users := []User{
		{
			Name: "Ali",
			Age:  52,
			Id:   1,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 0,
		},
		{
			Name: "Ahmad",
			Age:  52,
			Id:   184,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 0,
		},
		{
			Name: "Reza",
			Age:  28,
			Id:   2,
			Addr: []Address{
				{City: "Karaj", Street: "Azadi", No: 8},
			},
			ParentId: 1,
		},
		{
			Name: "Dariush",
			Age:  52,
			Id:   185,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 184,
		},
		{
			Name: "Sara",
			Age:  24,
			Id:   3,
			Addr: []Address{
				{City: "Shiraz", Street: "Chamran", No: 21},
			},
			ParentId: 1,
		},
		{
			Name: "Darvish",
			Age:  52,
			Id:   186,
			Addr: []Address{
				{City: "Tehran", Street: "Valiasr", No: 12},
			},
			ParentId: 184,
		},
		{
			Name: "Mina",
			Age:  31,
			Id:   4,
			Addr: []Address{
				{City: "Qom", Street: "Imam", No: 5},
			},
			ParentId: 0,
		},
		{
			Name: "Hossein",
			Age:  40,
			Id:   5,
			Addr: []Address{
				{City: "Mashhad", Street: "Sajjad", No: 18},
			},
			ParentId: 4,
		},
		{
			Name: "Niloofar",
			Age:  22,
			Id:   6,
			Addr: []Address{
				{City: "Isfahan", Street: "HashtBehesht", No: 33},
			},
			ParentId: 0,
		},
		{
			Name: "Amir",
			Age:  35,
			Id:   7,
			Addr: []Address{
				{City: "Qom", Street: "Bahonar", No: 9},
			},
			ParentId: 5,
		},
		{
			Name: "Fatemeh",
			Age:  27,
			Id:   8,
			Addr: []Address{
				{City: "Tehran", Street: "Kianpars", No: 44},
			},
			ParentId: 0,
		},
		{
			Name: "Mehdi",
			Age:  19,
			Id:   9,
			Addr: []Address{
				{City: "Tehran", Street: "Golha", No: 14},
			},
			ParentId: 8,
		},
		{
			Name: "Zahra",
			Age:  45,
			Id:   10,
			Addr: []Address{
				{City: "Tehran", Street: "Danesh", No: 2},
			},
			ParentId: 0,
		},
	}

	user := Sifu.Expr[User]()

	updated_result := collections.From(&Users).Where(user.Prop("Id").NumEq(10).Predicate()).Update(user.Prop("Addr").AppStruct(Address{
		Street: "La",
		City:   "La",
		State:  "La",
		Zip:    "La",
		No:     20,
	}).Predicate()).Collect()
	if updated_result[0].Addr[1].City != "La" {
		t.Errorf("Failed to set struct")
	}

}

func TestUpdateSetStruct(t *testing.T) {

	Users := []ForeignUser{

		{
			Name: "Ahmad",
			Age:  52,
			Id:   184,
			Addr: Address{
				City: "Tehran", Street: "Valiasr", No: 12,
			},
			ParentId: 0,
		},
	}

	user := Sifu.Expr[ForeignUser]()

	updatedResult := collections.From(&Users).Where(user.Prop("Id").NumEq(184).Predicate()).Update(user.Prop("Addr").SetStruct(Address{
		Street: "La",
		City:   "La",
		State:  "La",
		Zip:    "La",
		No:     20,
	}).Predicate()).Collect()

	if updatedResult[0].Addr.City != "La" {
		t.Errorf("Failed to set struct")
	}
}

// sorting priority test
func TestComplexSyntaxTakeAndUpdateAndSort(t *testing.T) {

	expr := Sifu.Expr[ComplexObjectToSearch]()

	result := collections.From(&items).Where(

		expr.Prop("Flag").True().And(
			expr.Prop("Name").StrIn([]string{"Jane", "christiano ronaldo"}),
		).And(expr.Prop("Id").NumSmaller(3)).Predicate(),
	).Update(expr.Prop("Name").StrApp(" Updated").Predicate()).Take(2).Collect()

	fmt.Println(result[0].Id)

	if result[0].Id != 1 {
		t.Errorf("Unstable fusion")
	}

	result = collections.From(&items).Where(

		expr.Prop("Flag").True().And(
			expr.Prop("Name").StrIn([]string{"Jane", "christiano ronaldo"}),
		).And(expr.Prop("Id").NumSmaller(3)).Predicate(),
	).Update(expr.Prop("Name").StrApp(" Updated").Predicate()).Take(2).Collect()

	if result[0].Id != 1 {
		t.Errorf("Unstable fusion")
	}

	result = collections.From(&items).Where(

		expr.Prop("Flag").True().And(
			expr.Prop("Name").StrIn([]string{"Jane", "christiano ronaldo"}),
		).Predicate(),
	).Update(expr.Prop("Name").StrApp(" Updated").Predicate()).Take(2).Collect()

	if result[0].Id != 1 {
		t.Errorf("Unstable fusion")
	}

	if result[1].Id != 3 {
		t.Errorf("Unstable fusions")
	}

}

func TestSort(t *testing.T) {

	expr := Sifu.Expr[ComplexObjectToSearch]()

	result := collections.From(&items).
		WhereEx(expr.Prop("Flag").True()).
		Take(2).SortEx(expr.Prop("Id").Less(), true).
		UpdateEx(expr.Prop("Name").SetString(" Updated")).
		Collect()

	if result[0].Id != 199999 || result[0].Name != " Updated" {
		t.Errorf("Expected 199999, got %d", result[0].Id)
	}
	if result[1].Id != 199997 || result[1].Name != " Updated" {
		t.Errorf("Expected 199997, got %d", result[0].Id)
	}

	result = collections.From(&items).WhereEx(expr.Prop("Flag").True()).Take(2).SortEx(expr.Prop("Id").Less(), false).UpdateEx(expr.Prop("Name").SetString(" Updated")).Collect()

	if result[0].Id != 1 {
		t.Errorf("Expected 1, got %d", result[0].Id)
	}
	if result[1].Id != 3 {
		t.Errorf("Expected 3, got %d", result[1].Id)
	}

}

func BenchmarkSort(b *testing.B) {

	expr := Sifu.Expr[ComplexObjectToSearch]()

	result := collections.From(&items).
		WhereEx(expr.Prop("Flag").True()).
		Take(2).SortEx(expr.Prop("Id").Less(), true).
		UpdateEx(expr.Prop("Name").SetString(" Updated")).
		Collect()

	result2 := collections.From(&items).
		WhereEx(expr.Prop("Flag").True()).
		Take(2).SortEx(expr.Prop("Id").Less(), false).
		UpdateEx(expr.Prop("Name").SetString(" Updated")).
		Collect()

	if result[0].Id != 199999 {

		b.Error("sort failed")
	}

	if result2[0].Id != 1 {

		b.Error("sort failed")
	}

}

func TestProjectionFusedWithOtherOperators(t *testing.T) {

	type Addr struct {
		City string
	}
	type Person struct {
		Name       string
		LastName   string
		Identifier int
		Mail       string
		Active     bool
		Address    []Addr
	}
	var personList []Person

	type SysUser struct {
		FName   string
		LName   string
		Id      int
		Email   string
		Enabled bool
		Address string
	}

	personList = append(personList, Person{
		Name:       "Jane",
		LastName:   "Doe",
		Identifier: 1,
		Address: []Addr{
			{
				City: "Los Angeles",
			},
			{
				City: "Washington",
			},
		},
		Active: true,
	})

	personList = append(personList, Person{
		Name:       "Mark",
		LastName:   "Shepard",
		Identifier: 2,
		Address: []Addr{
			{
				City: "NYC",
			},
			{
				City: "LA",
			},
		},
		Active: true,
	})

	var newUsers []SysUser

	MapPersonToSysUser := func(person Person) SysUser {

		user := SysUser{
			FName:   person.Name,
			LName:   person.LastName,
			Id:      person.Identifier,
			Email:   person.Mail,
			Enabled: person.Active,
		}
		if len(person.Address) > 0 {
			user.Address = fmt.Sprintf("%s mapped", person.Address[0].City)
		}

		return user

	}

	expr := Sifu.Expr[Person]()

	newUsers = collections.Project[Person, SysUser](
		collections.From(&personList).
			Where(expr.Prop("Identifier").NumBigger(0).Predicate()).Take(1).
			Sort(expr.Prop("Identifier").Less().Predicate(), true).Update(expr.Prop("Name").SetString("Updated").Predicate()),
		MapPersonToSysUser,
	)

	collections.From(&personList).
		Where(expr.Prop("Identifier").NumBigger(0).Predicate()).Take(20).Skip(2).
		Sort(expr.Prop("Identifier").Less().Predicate(), true).
		Update(expr.Prop("Name").StrApp(" - updated").Predicate()).
		Project(MapPersonToSysUser)

	if len(newUsers) > 1 {
		t.Errorf("Expected 1, got %d", len(newUsers))
	}
	if newUsers[0].FName != "Updated" {

		t.Errorf("Expected Updated, got %s", newUsers[0].FName)
	}

}

func TestMapGenericMethod(t *testing.T) {

	var personList []Persons

	personList = append(personList, Persons{
		Name:       "Jane",
		LastName:   "Doe",
		Identifier: 1,
		Address: []Addr{
			{
				City: "Los Angeles",
			},
			{
				City: "Washington",
			},
		},
		Active: true,
	})

	personList = append(personList, Persons{
		Name:       "Mark",
		LastName:   "Shepard",
		Identifier: 2,
		Address: []Addr{
			{
				City: "NYC",
			},
			{
				City: "LA",
			},
		},
		Active: true,
	})

	var newUsers []SysUser

	MapPersonToSysUser := func(person Persons) SysUser {
		user := SysUser{
			FName:   person.Name,
			LName:   person.LastName,
			Id:      person.Identifier,
			Email:   person.Mail,
			Enabled: person.Active,
		}
		if len(person.Address) > 0 {
			user.Address = fmt.Sprintf("%s mapped", person.Address[0].City)
		}
		return user
	}

	expr := Sifu.Expr[Persons]()

	newUsers = collections.From(&personList).
		Where(expr.Prop("Identifier").NumBigger(1).Predicate()).
		Project[SysUser](MapPersonToSysUser)

	if newUsers[0].Id <= 1 {
		t.Error("Projection Failed")
	}

	fmt.Println(newUsers[0].Address)

}
