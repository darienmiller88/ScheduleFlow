package models

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSpecialist_Validate(t *testing.T) {
	tests := []struct {
		name    string
		model   Specialist
	}{
		{
			name: "Valid Specialist",
			model: Specialist{
				FirstName: "Darien",
				LastName:  "Miller",
				Email:     "darien@ucpnyc.org",
				Password:  "Password1!",
				PhoneNumber: "718-953-9911",
				Specialty: "Computer",
			},
		},
		{
			name: "Invalid First Name",
			model: Specialist{
				FirstName: "D",
				LastName:  "Miller",
				Email:     "darien@ucpnyc.org",
				Password:  "Password1!",
				PhoneNumber: "718-953-9911",
				Specialty: "Computer",
			},
		},
		{
			name: "Invalid Last Name",
			model: Specialist{
				FirstName: "Darien",
				LastName:  "M",
				Email:     "darien@ucpnyc.org",
				Password:  "Password1!",
				PhoneNumber: "718-953-9911",
				Specialty: "Computer",
			},
		},
		{
			name: "Invalid Email",
			model: Specialist{
				FirstName: "Darien",
				LastName:  "Miller",
				Email:     "darien425@gmail.com",
				Password:  "Password1!",
				PhoneNumber: "718-953-9911",
				Specialty: "Computer",
			},
		},
		{
			name: "Invalid Password",
			model: Specialist{
				FirstName: "Darien",
				LastName:  "Miller",
				Email:     "darien@ucpnyc.org",
				Password:  "password",
				PhoneNumber: "718-953-9911",
				Specialty: "Computer",
			},
		},
		{
			name: "Invalid Specialty",
			model: Specialist{
				FirstName: "Darien",
				LastName:  "Miller",
				Email:     "darien@ucpnyc.org",
				Password:  "password",
				PhoneNumber: "718-953-9911",
				Specialty: "Specialty is far too long and needs to be shortened",
			},
		},
		{
			name: "Invalid Phone Number",
			model: Specialist{
				FirstName: "Darien",
				LastName:  "Miller",
				Email:     "darien@ucpnyc.org",
				Password:  "password",
				PhoneNumber: "78-93-9911",
				Specialty: "Computer",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := test.model.Validate()

			if err != nil{
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSpecialist_validateFirstAndLastName(t *testing.T) {
	tests := []struct {
		name      string
		firstName string
		lastName  string
	}{
		{"Valid", "Darien", "Miller"},
		{"First Name Too Short", "D", "Miller"},
		{"Last Name Too Short", "Darien", "M"},
		{"First Name Too Long", strings.Repeat("A", 21), "Miller"},
		{"Last Name Too Long", "Darien", strings.Repeat("A", 21)},
		{"Minimum Boundary", "Da", "Mi"},
		{"Maximum Boundary", strings.Repeat("A", 20), strings.Repeat("B", 20)},
	} 

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := Specialist{
				FirstName: test.firstName,
				LastName:  test.lastName,
			}

			err := s.validateFirstAndLastName()

			if err != nil {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSpecialist_validateEmailDomain(t *testing.T) {
	tests := []struct {
		name    string
		email   string
	}{
		{"Valid", "darien@ucpnyc.org"},
		{"Missing Domain", "darien"},
		{"Wrong Domain", "darien@yahoo.com"},
		{"Empty", ""},
		{"Only Domain", "@ucpnyc.org"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := Specialist{
				Email: test.email,
			}

			err := s.validateEmail()

			if err != nil {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSpecialist_validatePassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
	}{
		{"Valid", "Password1!"},
		{"No Uppercase", "password1!"},
		{"No Lowercase", "PASSWORD1!"},
		{"No Number", "Password!"},
		{"No Symbol", "Password1"},
		{"Only Uppercase", "PASSWORD"},
		{"Only Lowercase", "password"},
		{"Only Numbers", "12345678"},
		{"Only Symbols", "!@#$%^&*"},
		{"All Requirements", "Abc123$%"},
		{"Too Short", "abc"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			s := Specialist{
				Password: test.password,
			}

			err := s.validatePassword()

			if err != nil {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestSpecialist_validateSpecialty(t *testing.T){
	tests := []struct{
		name string
		specialty string
	}{
		{
			name: "Valid specialty",
			specialty: "Computer",
		},
		{
			name: "Too long",
			specialty: "fcgvbhjndcrtghjnimdxgvhjnftgyhujik",
		},
		{
			name: "Too short",
			specialty: "an",
		},
	}

	for _, test := range tests {
		specialist := Specialist{
			Specialty: test.specialty,
		}

		t.Run(test.name, func(t *testing.T) {
			err := specialist.validateSpecialty()

			if err != nil {
				require.Error(t, err)
			}else{
				require.NoError(t, err)
			}
		})
	}
}

func TestSpecialist_validatePhoneNumber(t *testing.T){
	tests := []struct{
		name string
		phoneNumber string
	}{
		{
			name: "Valid phone number",
			phoneNumber: "999-999-9999",
		},
		{
			name: "Invalid phone number: contains correct substring",
			phoneNumber: "000-000-0000 correct phone number",
		},
		{
			name: "Invalid phone number: no dashes",
			phoneNumber: "888888888",
		},
		{
			name: "Invalid phone number: not enough dashes",
			phoneNumber: "999-4448888",
		},
	}

	for _, test := range tests {
		specialist := Specialist{
			PhoneNumber: test.phoneNumber,
		}

		t.Run(test.name, func(t *testing.T) {
			err := specialist.validatePhoneNumber()

			if err != nil {
				require.Error(t, err)
			}else{
				require.NoError(t, err)
			}
		})
	}
}