package hook

import (
	"context"
	"gbsgf/internal/consts"
	"gbsgf/internal/library/contexts"
	"sync"
	"time"

	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gctx"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/os/gtimer"
)

type visitor struct {
	lastSeen *gtime.Time
}

var (
	visitors = make(map[int64]*visitor)
	mtx      sync.Mutex
)

// Run a background goroutine to remove old entries from the visitors map.
func init() {
	go cleanupVisitors()
}

// Every minute check the map for visitors that haven't been seen for
// more than 3 minutes and delete the entries.
func cleanupVisitors() {
	gtimer.AddSingleton(gctx.New(), time.Minute, func(ctx context.Context) {
		mtx.Lock()
		for userId, v := range visitors {
			if gtime.Now().Sub(v.lastSeen) > 3*time.Minute {
				delete(visitors, userId)
			}
		}
		mtx.Unlock()
	})
}

func allow(userId int64) bool {
	mtx.Lock()
	defer mtx.Unlock()
	v, exists := visitors[userId]
	if !exists {
		visitors[userId] = &visitor{gtime.Now()}
		return true
	}

	if gtime.Now().Sub(v.lastSeen) > time.Second*3 {
		v.lastSeen = gtime.Now()
		return true
	}
	return false
}

// 更新后台用户最后活跃
func (s *sHook) lastUserActive(r *ghttp.Request) {
	if r.IsFileRequest() {
		return
	}

	var (
		ctx  = r.Context()
		user = contexts.GetUser(ctx)
	)

	if user == nil || user.App != consts.AppApi {
		return
	}

	if allow(user.Id) {
		//TODO:
		// simple.SafeGo(ctx, func(ctx context.Context) {
		// 	_, err := g.Model("gbsgf_user").
		// 		Ctx(ctx).
		// 		Where("id", user.Id).
		// 		Data(g.Map{"last_active_at": gtime.Now()}).
		// 		Update()
		// 	if err != nil {
		// 		g.Log().Warningf(ctx, "hook lastActive err:%+v, memberId:%v", err, member.Id)
		// 	}
		// })
	}
}
