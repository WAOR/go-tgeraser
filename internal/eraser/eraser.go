package eraser

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/WAOR/go-tgeraser/internal/config"
	"github.com/en9inerd/go-pkgs/promptio"
	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/tg"
)

type Eraser struct {
	api      *tg.Client
	sender   *message.Sender
	cfg      *config.Config
	logger   *slog.Logger
	entities []entity
}

func New(api *tg.Client, cfg *config.Config, logger *slog.Logger) *Eraser {
	return &Eraser{
		api:    api,
		sender: message.NewSender(api),
		cfg:    cfg,
		logger: logger,
	}
}

func (e *Eraser) Run(ctx context.Context) error {
	if err := e.determineEntities(ctx); err != nil {
		return fmt.Errorf("确定目标实体失败: %w", err)
	}

	if len(e.entities) == 0 {
		fmt.Println("没有需要处理的实体。")
		return nil
	}

	startTime := time.Now()
	fmt.Printf("\n删除开始时间：%s\n", startTime.Format(time.RFC3339))

	if err := e.deleteMessagesFromEntities(ctx); err != nil {
		return err
	}

	finishTime := time.Now()
	fmt.Printf("删除完成时间：%s\n", finishTime.Format(time.RFC3339))
	fmt.Printf("总耗时：%s\n\n", finishTime.Sub(startTime).Round(time.Millisecond))

	return nil
}

func (e *Eraser) determineEntities(ctx context.Context) error {
	if len(e.cfg.Peers) > 0 {
		return e.getEntitiesByPeers(ctx)
	}
	if e.cfg.WipeEverything {
		return e.loadFilteredEntities(ctx)
	}
	return e.getUserSelectedEntity(ctx)
}

func (e *Eraser) getEntitiesByPeers(ctx context.Context) error {
	for _, peer := range e.cfg.Peers {
		ent, err := e.resolvePeer(ctx, peer)
		if err != nil {
			return fmt.Errorf("解析目标会话 %q 失败: %w", peer, err)
		}
		e.entities = append(e.entities, *ent)
	}
	return nil
}

func (e *Eraser) resolvePeer(ctx context.Context, peer string) (*entity, error) {
	if !isNumeric(peer) {
		username := strings.TrimPrefix(peer, "@")
		resolved, err := e.api.ContactsResolveUsername(ctx, &tg.ContactsResolveUsernameRequest{
			Username: username,
		})
		if err != nil {
			return nil, fmt.Errorf("解析用户名 %q 失败: %w", username, err)
		}
		return entityFromResolved(resolved)
	}

	// For numeric IDs, fetch all dialogs (ignore --limit) to find the entity
	peerID, _ := strconv.ParseInt(peer, 10, 64)
	dialogs, err := e.getAllDialogs(ctx, 0)
	if err != nil {
		return nil, fmt.Errorf("获取对话列表失败: %w", err)
	}
	for _, d := range dialogs {
		if d.id == peerID {
			return &d, nil
		}
	}
	return nil, fmt.Errorf("在对话列表中未找到 ID 为 %d 的实体", peerID)
}

func (e *Eraser) loadFilteredEntities(ctx context.Context) error {
	dialogs, err := e.getAllDialogs(ctx, e.cfg.Limit)
	if err != nil {
		return err
	}
	e.entities = filterByType(dialogs, e.cfg.EntityType)
	return nil
}

func (e *Eraser) getUserSelectedEntity(ctx context.Context) error {
	dialogs, err := e.getAllDialogs(ctx, e.cfg.Limit)
	if err != nil {
		return err
	}

	filtered := filterByType(dialogs, e.cfg.EntityType)
	if len(filtered) == 0 {
		return fmt.Errorf("未找到类型为 %q 的实体", e.cfg.EntityType)
	}

	printHeader("实体列表")
	for i, ent := range filtered {
		fmt.Printf("  %d. %s\t | %d\n", i+1, ent.displayName, ent.id)
	}

	input, err := promptio.ReadLine(ctx, "\n请选择目标编号: ")
	if err != nil {
		return fmt.Errorf("读取输入失败: %w", err)
	}
	num, err := strconv.Atoi(input)
	if err != nil || num < 1 || num > len(filtered) {
		return fmt.Errorf("无效的选择: %s", input)
	}

	chosen := filtered[num-1]
	fmt.Printf("已选择：%s\n", chosen.displayName)
	e.entities = []entity{chosen}
	return nil
}
