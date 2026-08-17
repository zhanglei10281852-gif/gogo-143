# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

短距离的移动被算成了跑满速度，时间和峰值都不对。内置例子 creep 里每次移动只有 1.50 m，吊杆 LX1 的速度上限 1.20 m/s、加减速率 0.60 m/s2。batten profile -show creep -hoist LX1 打出的是 1.500 m in 4.250 s, peak 1.200 m/s, ramp 2.000 s, cruise 0.250 s, trapezoid：它认为吊杆加速到 1.20 m/s、匀速 0.25 s、再减速停下。可这不成立：以 0.60 m/s2 加到 1.20 m/s 要 2 秒、走 1.20 m，再减速停下又要 2 秒、又走 1.20 m，光加减速就是 2.40 m，比这次要走的 1.50 m 还多，吊杆根本没有机会跑到 1.20 m/s。正确的走法是加速到能加到的那个峰值就直接减速，1.50 m 应当用 3.162 s、峰值 0.949 m/s、没有匀速段。整台戏跟着错：batten cues -show creep 打出全长 18.50 s，四条提示每条 4.25 s，而实际是 14.15 s、每条 3.16 s，四条提示的开始时间因此一路往后推了几秒。距离越短错得越离谱：0.40 m 也照样报成有匀速段。距离大一些就正常了，同一支吊杆走 3.00 m 或 12.00 m 打出的都是货真价实的梯形。提示表的时间是从这些时长上算出来的：一条提示要跑多久、下一条 standby 什么时候能喊、ONEND 挂上去的提示什么时候动，全都跟着这个数走，算长了就会让操作员在台上干等，算错了则会让互锁判断跟着错。请修复太短的移动被当成跑满速度的问题，同时保持够长的移动仍是梯形（两段加减速加一段匀速）、峰值不超过要求的速度、profile 报出的距离与时长自洽、按时间给定的移动的既有算法、以及提示表与步进表的格式等既有行为不变，并保证全量测试通过。

## 含 Bug 版本

- 仓库：zhanglei10281852-gif/gogo-143
- 仓库地址：https://github.com/zhanglei10281852-gif/gogo-143.git
- parent SHA：3d0ec358c94cf3f3a08af1e70d7440fb6a404906

## 复现步骤

```bash
git clone -- https://github.com/zhanglei10281852-gif/gogo-143.git bug-repro
cd bug-repro
git checkout --detach 3d0ec358c94cf3f3a08af1e70d7440fb6a404906
go test -timeout=120s -count=1 -v ./internal/motion -run "^TestShortMovesAreTriangles$"
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s -count=1 -v ./internal/motion -run "^TestShortMovesAreTriangles$"
=== RUN   TestShortMovesAreTriangles
    short_move_test.go:25: 1.50 m is under the 2.40 m it takes to ramp up and down, so it cannot cruise: {Distance:1.5 Duration:4.25 Peak:1.2 Accel:0.6 RampTime:2 CruiseTime:0.25000000000000006 Triangular:false}
--- FAIL: TestShortMovesAreTriangles (0.00s)
FAIL
FAIL	batten/internal/motion	0.003s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s -count=1 -v ./internal/motion -run "^TestShortMovesAreTriangles$"
=== RUN   TestShortMovesAreTriangles
    short_move_test.go:25: 1.50 m is under the 2.40 m it takes to ramp up and down, so it cannot cruise: {Distance:1.5 Duration:4.25 Peak:1.2 Accel:0.6 RampTime:2 CruiseTime:0.25000000000000006 Triangular:false}
--- FAIL: TestShortMovesAreTriangles (0.01s)
FAIL
FAIL	batten/internal/motion	0.139s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

按速度给定的移动，当距离小于加速到该速度再减速停下所需的距离（速度平方除以加减速率）时是三角形：没有匀速段，峰值等于距离乘加减速率的平方根，时长等于二倍的距离除以加减速率的平方根，两段加减速走过的距离正好等于这次要走的距离；1.50 m 在 1.20 m/s 与 0.60 m/s2 下回到 3.162 s 与峰值 0.949 m/s，0.40 m、1.00 m、2.00 m、2.39 m 同样是三角形且峰值不超过 1.20 m/s；恰好等于临界距离 2.40 m 时仍是三角形且峰值正好 1.20 m/s，略大于临界距离时开始有匀速段、峰值等于 1.20 m/s 且时长更长；任意距离下 profile 报出的加减速距离加匀速距离等于该次距离，走到时长末尾正好抵达；batten profile -show creep -hoist LX1 回到 1.500 m in 3.162 s, peak 0.949 m/s, ramp 1.581 s, cruise 0.000 s, triangle，batten cues -show creep 回到全长 14.15 s、每条提示 3.16 s；按时间给定的移动、不可能完成的移动的报错、flyout 与 transform 等例子的时长都不回归；internal/motion 的 TestFromSpeedTrapezoid 这处同源连带失败一并恢复；定向测试、全量 go test -timeout=120s -count=1 ./... 与 go build ./... && go vet ./... 全部通过；校准与远端复跑均在 golang:1.22 linux/amd64 单架构完成。
