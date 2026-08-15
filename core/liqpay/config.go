package liqpay

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	PublicKey  string
	PrivateKey string
	APIURL     string
}

func LoadConfig() Config {
	return Config{
		PublicKey:  os.Getenv("LIQPAY_PUBLIC_KEY"),
		PrivateKey: os.Getenv("LIQPAY_PRIVATE_KEY"),
		APIURL:     os.Getenv("LIQPAY_API_URL"),
	}
}

func ProcessPayment(
	ctx context.Context,
	config Config,
	orderID int,
	amount float64,
	currency string,
	description string,
	card string,
	cardExpMonth string,
	cardExpYear string,
) (string, error) {

	payment := map[string]any{
		"version":        3,
		"public_key":     config.PublicKey,
		"private_key":    config.PrivateKey,
		"action":         "pay",
		"amount":         amount,
		"currency":       currency,
		"description":    description,
		"order_id":       orderID,
		"card":           card,
		"card_exp_month": cardExpMonth,
		"card_exp_year":  cardExpYear,
	}

	jsonData, err := json.Marshal(payment)
	if err != nil {
		return "", err
	}

	data := base64.StdEncoding.EncodeToString(jsonData)

	signString := config.PrivateKey + data + config.PrivateKey

	hash := sha1.Sum([]byte(signString))

	signature := base64.StdEncoding.EncodeToString(hash[:])

	form := url.Values{}
	form.Set("data", data)
	form.Set("signature", signature)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		config.APIURL,
		bytes.NewBufferString(form.Encode()),
	)

	if err != nil {
		return "", err
	}

	req.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	response, err := http.DefaultClient.Do(req)

	if err != nil {
		return "", err
	}

	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)

	if err != nil {
		return "", err
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return "", fmt.Errorf(
			"liqpay returned status %s",
			strconv.Itoa(response.StatusCode),
		)
	}

	var liqPayResponse struct {
		Status string `json:"status"`
	}

	if err := json.Unmarshal(
		responseBody,
		&liqPayResponse,
	); err != nil {
		return "", err
	}

	return strings.TrimSpace(
		liqPayResponse.Status,
	), nil
}
