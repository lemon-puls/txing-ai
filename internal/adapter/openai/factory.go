package openai

import (
	"sync"

	"txing-ai/internal/adapter/common"
	"txing-ai/internal/iface"
)

// https://code.poloapi.com/

type OpenaiFactory struct {
	// apiKey -> requester
	requesterMap map[string]adaptercommon.ChatRequester
	mu           sync.RWMutex
}

func (v *OpenaiFactory) CreateChatRequester(conf iface.ChannelConfig) (adaptercommon.ChatRequester, error) {
	// 判断 requester 是否已经存在，如果存在直接返回，否则新建一个
	secret := conf.GetRandomSecret()
	cacheKey := conf.GetEndpoint() + "\x00" + secret

	v.mu.RLock()
	if requester, ok := v.requesterMap[cacheKey]; ok {
		v.mu.RUnlock()
		return requester, nil
	}
	v.mu.RUnlock()

	v.mu.Lock()
	defer v.mu.Unlock()
	// 双重检查，避免并发重复创建
	if requester, ok := v.requesterMap[cacheKey]; ok {
		return requester, nil
	}
	requester := NewChatClient(conf.GetEndpoint(), secret)
	v.requesterMap[cacheKey] = requester
	return requester, nil
}

func NewOpenaiFactory() *OpenaiFactory {
	return &OpenaiFactory{
		requesterMap: make(map[string]adaptercommon.ChatRequester),
	}
}

var _ adaptercommon.ChatRequesterFactory = (*OpenaiFactory)(nil)
