package registry

import (
	"bytes"
	"errors"
	"regexp"
	"encoding/gob"
	"github.com/akrylysov/pogreb"
)

//Type 0 for A, 1 for AAAA and 2 for CNAME
type Domain struct {
	Type uint8
	Value string
}

func AddDomain(domain, value string, domainType uint8) error {
	// checks if valid domain
	var domainRegex = `^(?:[a-zA-Z0-9]{1,63}\.)*[a-zA-Z0-9]{1,63}$`
	re := regexp.MustCompile(domainRegex)
	if !re.MatchString(domain) {
		return errors.New("Invalid domain name")
	}

	// opening database
	db, errOpen := pogreb.Open("domains", nil)
	if errOpen != nil {
		return errOpen
	}

	domainField := Domain{domainType, domain}

	// encoding the Struct into bytes
	buf := new(bytes.Buffer)
	enc := gob.NewEncoder(buf)
	if errEnc := enc.Encode(domainField); errEnc != nil {
		return errEnc
	}
	fieldBytes := buf.Bytes()

	// adding new domain record to registry
	errPut := db.Put([]byte(domain), fieldBytes)
	if errPut != nil {
		return errPut
	}
	defer db.Close()
	
	return nil
}

func GetDomain(domain string) (string, uint8, error) {
	// opening database
	db, errOpen := pogreb.Open("domains", nil)
	if errOpen != nil {
		return "", 0, errOpen
	}

	//getting domain record
	bytesField, errGet := db.Get([]byte(domain))
	if errGet != nil {
		return "", 0, errGet
	}

	//decoding domain field
	var domainField Domain
	dec := gob.NewDecoder(bytes.NewReader(bytesField))
	if errDec := dec.Decode(&domainField); errDec != nil {
		return "", 0, errDec
	}

	return domainField.Value, domainField.Type, nil
}

func DeleteDomain(domain string) error {
	// opening database
	db, errOpen := pogreb.Open("domains", nil)
	if errOpen != nil {
		return errOpen
	}

	errDel := db.Delete([]byte(domain))
	if errDel != nil {
		return errDel
	}
	
	return nil
}

func UpdateDomain(domain, value string, newType uint8) error {
	errDel := DeleteDomain(domain)
	if errDel != nil {
		return errDel
	}

	errAdd := AddDomain(domain, value, newType)
	if errAdd != nil {
		return errAdd
	}

	return nil
}
