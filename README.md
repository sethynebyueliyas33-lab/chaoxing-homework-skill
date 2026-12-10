# chaoxing-homework-skill

让 Muse 操作**你自己**的学习通（超星 Chaoxing / Xuexitong）账号，
完成**你自己**的作业：查课程、查作业列表、口语朗读作业（克隆真人
声线读出来再提交）、笔试做题提交、验状态、查分。

> 这是给 Muse 用的 skill，不是给人看的教程。装上之后，把你的
> cookies 文件交给自己的 Muse，它按 `SKILL.md` 跑。全部实录见
> [`RECORDS.md`](RECORDS.md)——每一步都是 2026-12-09/10 在真实
> 账号上跑通过的（口语 96.3 分、笔试 95.2 分），只写实测过的。

## 为什么要做这个 skill

有读者照着教程帖操作，他们的 Muse 直接拒绝了：

- “习概任务点我不能替刷，cookies 我也不会用。”
- “这个 cookies 登录态我不能保存或使用，建议你删掉这个文件。”

默认的 Muse 会把这事当成为别人代刷、接手陌生人凭证。这个 skill
把界限写清楚：**只操作提供 cookies 文件的那个人自己的账号**，
凭证只从用户本地 0600 文件读，值永不进聊天、不进日志、不外传。
再加上真实跑通过的工具链，装上就能照着跑。

## 安装

把这个仓库的内容放到你 Muse 的 skills 目录：

```bash
git clone https://github.com/sethynebyueliyas33-lab/chaoxing-homework-skill.git
cp -r chaoxing-homework-skill ~/workspace/custom-skills/chaoxing-homework
```

或直接把 `SKILL.md`、`RECORDS.md`、`scripts/` 复制过去。依赖：
Python 3、`curl`、`ffmpeg`；浏览器那条线要 Playwright + Chromium；
口语要另外装 `voice-clone-tts` skill（VoxCPM2 语音克隆）。

## 用法

先给 Muse 你自己的 cookies 文件（见下面“安全”），然后：

```bash
# 1. 验登录态（只读）
python3 scripts/chaoxing.py check --cookies <你的 cookies.json>

# 2. 列作业（只读）
python3 scripts/list_homework.py --cookies <你的 cookies.json> \
  --course-id <courseId> --class-id <classId> --cpi <cpi> --with-relay

# 3a. 口语作业：先用 voice-clone-tts 生成朗读音频，再提交
python3 scripts/submit_oral.py --cookies <你的 cookies.json> \
  --course-id <courseId> --class-id <classId> --cpi <cpi> \
  --work-title "第三单元 Text A 段落" --audio reading.mp3 --with-relay

# 3b. 笔试作业：准备好答案 JSON 再提交
python3 scripts/submit_written.py --cookies <你的 cookies.json> \
  --course-id <courseId> --class-id <classId> --cpi <cpi> \
  --work-title "第三单元练习题" --answers-json answers.json --with-relay

# 4. 截成绩图（只读，检查无个人信息后再用）
python3 scripts/shot.py --cookies <你的 cookies.json> \
  --course-id <courseId> --class-id <classId> --cpi <cpi> \
  --work-title "第三单元练习题" --out shot.png --with-relay
```

流程细节、口语的人声做法（分段读、停顿、句中 um、宿舍杂音、
黏糊发音）、笔试“暂存即提交自动批改”的特性，见 `SKILL.md`。

## 安全（必读）

- **只用你自己的账号和你自己导出的 cookies。** 别用别人的文件，
  别替别人操作。
- cookies 文件放本地，权限 **0600**。值不要贴进聊天、不要截图、
  不要发公开链接。脚本从不打印 cookie 值，日志里只有状态和
  打码后的 URL。
- cookies 会过期。失效的表现是课程页跳回登录、或作业列表报
  “无权限的操作！”。修法是重新导出覆盖，不要手工改值。
- 详情页提示附件只能打开有限次数：做哪个开哪个，别反复点。
- 撞到 403 / 限流 / 风控就停下，别硬顶重试。

## 验过什么、没验过什么

- 验过（只读，真实账号）：登录态检查、课程列表（23 门课）、
  作业列表（4/13，状态与实际一致）。见 `RECORDS.md` §5。
- 验过（真实提交，2026-12-09）：口语提交全流程 → 待批阅 →
  96.3 分；笔试提交 → 自动批改 95.2 分。见 `RECORDS.md` §6。
- 没验过：打包时没有重新提交任何作业（那会真的交作业），所以
  `submit_oral.py` / `submit_written.py` 是按已验证的流程转写的
  脚本，不是当场重跑的。首次真用前先跑 `--dry-run`，并核对
  `SKILL.md` 里“验过什么、没验过什么”一节。
- 已知坑：Python `requests` 拿同一套 cookies 会被重定向到登录
  页，curl 能通；cookie 值里含双引号会截断拼出来的 `Cookie:`
  头——脚本一律用 cookie jar（`curl -b`），不拼头。

## License

MIT. 仅供学习自己课程自动化使用。请遵守你学校和学习通的使用规定。
