package service

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/beevik/etree"
)

func GetCentralBankRate() (string, error) {

	fromDate := time.Now().
		AddDate(0, 0, -30).
		Format("2006-01-02")

	toDate := time.Now().
		Format("2006-01-02")

	soapRequest := fmt.Sprintf(`
<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
    <soap12:Body>
        <KeyRate xmlns="http://web.cbr.ru/">
            <fromDate>%s</fromDate>
            <ToDate>%s</ToDate>
        </KeyRate>
    </soap12:Body>
</soap12:Envelope>
`,
		fromDate,
		toDate,
	)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	req, err := http.NewRequest(
		"POST",
		"https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx",
		bytes.NewBuffer([]byte(soapRequest)),
	)

	if err != nil {
		return "", err
	}

	req.Header.Set(
		"Content-Type",
		"application/soap+xml; charset=utf-8",
	)

	req.Header.Set(
		"SOAPAction",
		"http://web.cbr.ru/KeyRate",
	)

	resp, err := client.Do(req)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	rawBody, err := io.ReadAll(resp.Body)

	if err != nil {
		return "", err
	}

	doc := etree.NewDocument()

	err = doc.ReadFromBytes(rawBody)

	if err != nil {
		return "", err
	}

	rateElement := doc.FindElement("//Rate")

	if rateElement == nil {
		return "", fmt.Errorf("rate not found")
	}

	return rateElement.Text(), nil
}