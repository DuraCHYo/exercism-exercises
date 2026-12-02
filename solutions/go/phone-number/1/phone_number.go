package phonenumber

import (
	"strings"
	"errors"
)

func Number(phoneNumber string) (string, error) {
    var b strings.Builder
    for _, ch := range phoneNumber {
        if ch >= '0' && ch <= '9' {
            b.WriteRune(ch)
        }
    }
    res := b.String()

    if len(res) == 11 {
        if res[0] != '1' {
            return "", errors.New("invalid 11-digit number")
        }
        res = res[1:]
    }
    if len(res) != 10 {
        return "", errors.New("invalid length")
    }
    if res[0] == '0' || res[0] == '1' {
        return "", errors.New("invalid area code")
    }
    if res[3] == '0' || res[3] == '1' {
        return "", errors.New("invalid exchange code")
    }
    return res, nil
}

func AreaCode(phoneNumber string) (string, error) {
    code, err := Number(phoneNumber)
    if err != nil {
        return "", err
    }
    return code[:3], nil
}

func Format(phoneNumber string) (string, error) {
    number, err := Number(phoneNumber)
    if err != nil {
        return "", err
    }
    return "(" + number[:3] + ") " + number[3:6] + "-" + number[6:], nil
}
