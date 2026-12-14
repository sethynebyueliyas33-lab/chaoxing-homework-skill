# Examples

Read-only first, one step per message. Replace placeholders with your own values.

## 1. Verify login state (read-only)

```bash
python3 scripts/chaoxing.py check --cookies ~/chaoxing-cookies.json
```

## 2. Validate the cookies file shape (no values printed)

```bash
cd scripts/healthcheck-go && go run . ~/chaoxing-cookies.json
```

## 3. List homework (read-only)

```bash
python3 scripts/list_homework.py --help
```

## 4. Dry-run a submission before sending

```bash
python3 scripts/submit_written.py --help   # look for --dry-run
```
