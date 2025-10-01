package registry

import (
    "errors"
    "regexp"
    "net"
)

func addADomain(domain, ip string) error {
    // checking if ip address is valid IPV4
    var isIPV4 bool
    parsedIP := net.ParseIP(ip)
    isIPV4 = parsedIP.To4() != nil
    if !isIPV4 {
        return errors.New("Invalid IPV4 address")
    }

    AddDomain(domain, ip, 0)
    return nil
}

func addAAAADomain(domain, ip string) error {
    // checking if ip address is valid IPV6
    var isIPV6 bool
    parsedIP := net.ParseIP(ip)
    isIPV6 = parsedIP.To4() == nil
    if !isIPV6 {
        return errors.New("Invalid IPV6 address")
    }

    AddDomain(domain, ip, 1)
    return nil
}

func addCNAMEDomain(domain, cname string) error {
    // checking if valid cname
    var isCNAME bool
    if len(cname) == 0 || len(cname) > 253 {
        return errors.New("Invalid CNAME length")
    }
    label := `([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9]
)?)`
    domainRegex := `^` + label + `(\\.` + label + `)*$`
    matched, _ := regexp.MatchString(domainRegex, cname)

    isCNAME = matched
    if !isCNAME {
        return errors.New("Invalid CNAME")
    }

    AddDomain(domain, cname, 2)
    return nil
}

func CreateDomain(domain, value string, dnType uint8) error {
	var err error
	if dnType == 0 {
		err = addADomain(domain, value)
	} else if dnType == 1 {
		err = addAAAADomain(domain, value)
	} else {
		err = addCNAMEDomain(domain, value)
	}
	return err
}
