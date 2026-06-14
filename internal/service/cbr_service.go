package service

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/beevik/etree"
	"github.com/sirupsen/logrus"
)

// тянет ключевую ставку по soap и кеширует на час, чтобы не дёргать ЦБ на каждый кредит
type CBRClient struct {
	httpClient *http.Client
	log        *logrus.Logger

	mu       sync.Mutex
	cached   float64
	cachedAt time.Time
}

const cbrCacheTTL = time.Hour

func NewCBRClient(log *logrus.Logger) *CBRClient {
	return &CBRClient{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		log:        log,
	}
}

// чистая ставка ЦБ, без маржи банка
func (c *CBRClient) KeyRate() (float64, error) {
	c.mu.Lock()
	if c.cached > 0 && time.Since(c.cachedAt) < cbrCacheTTL {
		rate := c.cached
		c.mu.Unlock()
		return rate, nil
	}
	c.mu.Unlock()

	raw, err := c.sendRequest(buildSOAPRequest())
	if err != nil {
		return 0, err
	}
	rate, err := parseKeyRate(raw)
	if err != nil {
		return 0, err
	}

	c.mu.Lock()
	c.cached = rate
	c.cachedAt = time.Now()
	c.mu.Unlock()

	c.log.WithField("key_rate", rate).Info("получена ставка ЦБ")
	return rate, nil
}

func buildSOAPRequest() string {
	fromDate := time.Now().AddDate(0, 0, -30).Format("2006-01-02")
	toDate := time.Now().Format("2006-01-02")
	return fmt.Sprintf(`<?xml version="1.0" encoding="utf-8"?>
<soap12:Envelope xmlns:soap12="http://www.w3.org/2003/05/soap-envelope">
  <soap12:Body>
    <KeyRate xmlns="http://web.cbr.ru/">
      <fromDate>%s</fromDate>
      <ToDate>%s</ToDate>
    </KeyRate>
  </soap12:Body>
</soap12:Envelope>`, fromDate, toDate)
}

func (c *CBRClient) sendRequest(soapRequest string) ([]byte, error) {
	req, err := http.NewRequest(
		http.MethodPost,
		"https://www.cbr.ru/DailyInfoWebServ/DailyInfo.asmx",
		bytes.NewBufferString(soapRequest),
	)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/soap+xml; charset=utf-8")
	req.Header.Set("SOAPAction", "http://web.cbr.ru/KeyRate")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("запрос к ЦБ не прошёл: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("не прочитать ответ ЦБ: %w", err)
	}
	return body, nil
}

// берём самую свежую ставку, первый KR в diffgram это самый поздний
func parseKeyRate(raw []byte) (float64, error) {
	doc := etree.NewDocument()
	if err := doc.ReadFromBytes(raw); err != nil {
		return 0, fmt.Errorf("ошибка разбора XML от ЦБ: %w", err)
	}

	elements := doc.FindElements("//diffgram/KeyRate/KR")
	if len(elements) == 0 {
		return 0, errors.New("в ответе ЦБ нет данных по ставке")
	}

	rateElement := elements[0].FindElement("./Rate")
	if rateElement == nil {
		return 0, errors.New("в ответе ЦБ нет тега Rate")
	}

	var rate float64
	if _, err := fmt.Sscanf(rateElement.Text(), "%f", &rate); err != nil {
		return 0, fmt.Errorf("не разобрать значение ставки: %w", err)
	}
	return rate, nil
}
