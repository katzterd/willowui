package sg

import "github.com/katzterd/willow"

type TestRunner = willow.TestRunner

func LoadTestScript(data []byte) (*TestRunner, error) {
	return willow.LoadTestScript(data)
}
