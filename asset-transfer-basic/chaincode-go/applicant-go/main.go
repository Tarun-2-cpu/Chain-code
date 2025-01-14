package main

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/contractapi"
)

// ApplicantContract defines the Smart Contract structure
type ApplicantContract struct {
	contractapi.Contract
}

// Applicant defines the structure for an applicant
type Applicant struct {
	Name                  string `json:"name"`
	Email                 string `json:"email"`
	PhoneNumber           string `json:"phoneNumber"`
	Passport              string `json:"passport"`
	EducationalCertificate string `json:"educationalCertificate"`
	Timestamp             string `json:"timestamp"`
}

// RegisterApplicant adds a new applicant to the ledger
func (a *ApplicantContract) RegisterApplicant(ctx contractapi.TransactionContextInterface, name, email, phoneNumber, passport, certHash string) error {
	// Check if the applicant already exists
	exists, err := a.ApplicantExists(ctx, passport)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("an applicant with passport %s already exists", passport)
	}

	// Create a new applicant instance
	applicant := Applicant{
		Name:                  name,
		Email:                 email,
		PhoneNumber:           phoneNumber,
		Passport:              passport,
		EducationalCertificate: certHash,
		Timestamp:             time.Now().Format(time.RFC3339),
	}

	// Convert to JSON and save to ledger
	applicantJSON, err := json.Marshal(applicant)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(passport, applicantJSON)
}

// GetApplicant retrieves an applicant from the ledger by passport
func (a *ApplicantContract) GetApplicant(ctx contractapi.TransactionContextInterface, passport string) (*Applicant, error) {
	applicantJSON, err := ctx.GetStub().GetState(passport)
	if err != nil {
		return nil, err
	}
	if applicantJSON == nil {
		return nil, fmt.Errorf("applicant with passport %s does not exist", passport)
	}

	var applicant Applicant
	err = json.Unmarshal(applicantJSON, &applicant)
	if err != nil {
		return nil, err
	}
	return &applicant, nil
}


// GetAllApplicants to get all the Applicants from ledger
func (a *ApplicantContract) GetAllApplicants(ctx contractapi.TransactionContextInterface) ([]*Applicant, error) {
	iterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, err
	}
	defer iterator.Close()

	var applicants []*Applicant
	for iterator.HasNext() {
		response, err := iterator.Next()
		if err != nil {
			return nil, err
		}

		var applicant Applicant
		if err := json.Unmarshal(response.Value, &applicant); err != nil {
			return nil, err
		}
		applicants = append(applicants, &applicant)
	}

	return applicants, nil
}


// ApplicantExists checks if an applicant exists in the ledger
func (a *ApplicantContract) ApplicantExists(ctx contractapi.TransactionContextInterface, passport string) (bool, error) {
	applicantJSON, err := ctx.GetStub().GetState(passport)
	if err != nil {
		return false, err
	}
	return applicantJSON != nil, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(&ApplicantContract{})
	if err != nil {
		fmt.Printf("Error creating applicant chaincode: %s", err.Error())
		return
	}

	if err := chaincode.Start(); err != nil {
		fmt.Printf("Error starting applicant chaincode: %s", err.Error())
	}
}
