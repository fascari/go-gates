package sample

type fakeRepo struct{} // want "hand-written test double"

type stubClock struct{ now int } // want "hand-written test double"

type (
	mockSender struct{} // want "hand-written test double"
	sender     struct{}
)

type FakeExported struct{}

type fakeFunc func()
