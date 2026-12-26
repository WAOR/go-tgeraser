package eraser

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/gotd/td/telegram/query"
	"github.com/gotd/td/telegram/query/messages"
	"github.com/gotd/td/tg"
)

const deleteBatchSize = 100

type msgRef struct {
	id        int
	isService bool
}

func (e *Eraser) deleteMessagesFromEntities(ctx context.Context) error {
	var maxDate int
	if e.cfg.OlderThan > 0 {
		maxDate = int(time.Now().UTC().Add(-time.Duration(e.cfg.OlderThan) * time.Second).Unix())
	}

	for _, ent := range e.entities {
		if ent.peerType == "user" && e.cfg.DeleteConversation {
			if err := e.deleteConversation(ctx, ent, maxDate); err != nil {
				return err
			}
			continue
		}

		printHeader(fmt.Sprintf("正在获取「%s」的消息...", ent.displayName))
		msgs, err := e.getMessagesToDelete(ctx, ent, maxDate)
		if err != nil {
			return fmt.Errorf("获取「%s」的消息失败: %w", ent.displayName, err)
		}

		if len(msgs) == 0 {
			fmt.Println("\n没有可删除的消息。")
			continue
		}

		ids := make([]int, len(msgs))
		var service int
		for i, m := range msgs {
			ids[i] = m.id
			if m.isService {
				service++
			}
		}
		fmt.Printf("\n共找到 %d 条消息（普通消息 %d 条，服务消息 %d 条）。\n", len(msgs), len(msgs)-service, service)
		if service > 0 && ent.peerType != "user" {
			fmt.Println("注意：在没有管理员权限的情况下，服务消息可能无法删除；Telegram 会静默忽略无权删除的消息。")
		}

		if err := e.deleteMessages(ctx, ent, ids); err != nil {
			return fmt.Errorf("删除「%s」的消息失败: %w", ent.displayName, err)
		}
	}
	return nil
}

func (e *Eraser) deleteConversation(ctx context.Context, ent entity, maxDate int) error {
	printHeader(fmt.Sprintf("正在删除与用户「%s」的对话...", ent.displayName))

	req := &tg.MessagesDeleteHistoryRequest{
		Peer:  ent.peer,
		MaxID: 0,
	}
	req.SetRevoke(true)
	if maxDate > 0 {
		req.SetMaxDate(maxDate)
	}

	for {
		result, err := e.api.MessagesDeleteHistory(ctx, req)
		if err != nil {
			return fmt.Errorf("删除与「%s」的对话失败: %w", ent.displayName, err)
		}
		if result.Offset <= 0 {
			break
		}
	}

	fmt.Printf("\n已删除与用户「%s」的对话。\n\n", ent.displayName)
	return nil
}

func (e *Eraser) getMessagesToDelete(ctx context.Context, ent entity, maxDate int) ([]msgRef, error) {
	if len(e.cfg.MediaTypes) == 0 {
		return e.searchMessages(ctx, ent.peer, &tg.InputMessagesFilterEmpty{}, maxDate)
	}

	types := expandMediaTypes(e.cfg.MediaTypes)
	seen := make(map[int]msgRef)
	for _, mediaType := range types {
		filter := mediaFilter(mediaType)
		if filter == nil {
			continue
		}
		fmt.Printf("  正在获取%s消息...\n", mediaTypeLabel(mediaType))
		msgs, err := e.searchMessages(ctx, ent.peer, filter, maxDate)
		if err != nil {
			return nil, err
		}
		for _, m := range msgs {
			seen[m.id] = m
		}
	}

	return slices.Collect(maps.Values(seen)), nil
}

func (e *Eraser) searchMessages(ctx context.Context, peer tg.InputPeerClass, filter tg.MessagesFilterClass, maxDate int) ([]msgRef, error) {
	var all []msgRef

	builder := query.Messages(e.api).Search(peer).
		FromID(&tg.InputPeerSelf{}).
		Filter(filter).
		BatchSize(deleteBatchSize)

	if maxDate > 0 {
		builder = builder.MaxDate(maxDate)
	}

	err := builder.ForEach(ctx, func(_ context.Context, elem messages.Elem) error {
		_, isService := elem.Msg.(*tg.MessageService)
		all = append(all, msgRef{id: elem.Msg.GetID(), isService: isService})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("搜索消息失败: %w", err)
	}

	e.logger.Debug("已获取消息", "数量", len(all))
	return all, nil
}

func (e *Eraser) deleteMessages(ctx context.Context, ent entity, msgIDs []int) error {
	printHeader(fmt.Sprintf("正在删除「%s」中的消息...", ent.displayName))

	for i := 0; i < len(msgIDs); i += deleteBatchSize {
		end := min(i+deleteBatchSize, len(msgIDs))
		if _, err := e.sender.To(ent.peer).Revoke().Messages(ctx, msgIDs[i:end]...); err != nil {
			return fmt.Errorf("删除消息失败: %w", err)
		}
	}

	fmt.Printf("\n已请求删除「%s」中的 %d 条消息。\n\n", ent.displayName, len(msgIDs))
	return nil
}
