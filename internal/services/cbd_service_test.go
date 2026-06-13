package services_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"mephi_go_hw/internal/services"
)

// Пример валидного SOAP-ответа от ЦБ РФ
const validCBRResponse = `<?xml version="1.0" encoding="utf-8"?>
<soap:Envelope xmlns:soap="http://www.w3.org/2003/05/soap-envelope">
  <soap:Body>
    <KeyRateResponse xmlns="http://web.cbr.ru/">
      <KeyRateResult>
        <diffgr:diffgram xmlns:diffgr="urn:schemas-microsoft-com:xml-diffgram-v1">
          <KeyRate>
            <KR>
              <DT>2024-03-01T00:00:00</DT>
              <Rate>16.00</Rate>
            </KR>
          </KeyRate>
        </diffgr:diffgram>
      </KeyRateResult>
    </KeyRateResponse>
  </soap:Body>
</soap:Envelope>`

func TestParseXMLResponse_Success(t *testing.T) {
	rate, err := services.ParseXMLResponseForTest([]byte(validCBRResponse))
	require.NoError(t, err)
	assert.InDelta(t, 16.0, rate, 0.001)
}

func TestParseXMLResponse_NoKRElements(t *testing.T) {
	emptyXML := `<?xml version="1.0"?><soap:Envelope><soap:Body><diffgram><KeyRate></KeyRate></diffgram></soap:Body></soap:Envelope>`
	_, err := services.ParseXMLResponseForTest([]byte(emptyXML))
	assert.Error(t, err)
}

func TestParseXMLResponse_InvalidXML(t *testing.T) {
	_, err := services.ParseXMLResponseForTest([]byte("not xml at all <<<"))
	assert.Error(t, err)
}

func TestGetCentralBankRate_WithMockServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		assert.Contains(t, r.Header.Get("Content-Type"), "application/soap+xml")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(validCBRResponse))
	}))
	defer server.Close()

	rate, err := services.GetCentralBankRateFromURL(server.URL)
	require.NoError(t, err)
	assert.InDelta(t, 16.0, rate, 0.001) // чистая ставка ЦБ, маржа +5% добавляется в credit_service
}

func TestGetCentralBankRate_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal Server Error"))
	}))
	defer server.Close()

	_, err := services.GetCentralBankRateFromURL(server.URL)
	assert.Error(t, err)
}
