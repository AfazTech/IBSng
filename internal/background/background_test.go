package background

import(
 "context"
 "errors"
 "io"
 "log/slog"
 "testing"
 "time"

 "github.com/AfazTech/IBSng/internal/workers"
)

func TestMaintenanceLifecycle(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 log:=slog.New(slog.NewJSONHandler(io.Discard,nil))
 b,err:=start(ctx,workers.DefaultLimits(),log,5*time.Millisecond,time.Millisecond)
 if err!=nil{t.Fatal(err)}
 defer func(){stop,c:=context.WithTimeout(context.Background(),time.Second);defer c();if err:=b.Stop(stop);err!=nil{t.Error(err)}}()
 if s:=b.Snapshot();!s.Active||s.Completed<1||len(s.Maintenance)!=1||s.Maintenance[0].LastSuccess.IsZero(){t.Fatal(s)}
 deadline:=time.Now().Add(time.Second)
 for b.Snapshot().Completed<2{
  if time.Now().After(deadline){t.Fatal("maintenance did not recur")}
  time.Sleep(time.Millisecond)
 }
 cancel()
 stop,c:=context.WithTimeout(context.Background(),time.Second);defer c()
 if err:=b.Stop(stop);err!=nil{t.Fatal(err)}
 if s:=b.Snapshot();s.Active||s.Running!=0||s.Queued!=0{t.Fatal(s)}
}

func TestInvalidStart(t *testing.T){
 log:=slog.New(slog.NewJSONHandler(io.Discard,nil))
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,err:=Start(ctx,workers.DefaultLimits(),log);!errors.Is(err,context.Canceled){t.Fatal(err)}
 if _,err:=Start(context.Background(),workers.Limits{},log);!errors.Is(err,workers.ErrConfig){t.Fatal(err)}
 if _,err:=Start(context.Background(),workers.DefaultLimits(),nil);err==nil{t.Fatal("nil logger")}
}
