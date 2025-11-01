package models

type SentimentPoint struct {
	Value               int    `json:"value"`
	ValueClassification string `json:"value_classification"`
}

type Sentiment struct {
	Data SentimentPoint `json:"data"`
}
