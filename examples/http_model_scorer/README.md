# http_model_scorer

最小可运行的评分服务示例，用于 `RANK_STRATEGY=http_model`。

## 启动

```bash
cd examples/http_model_scorer
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
python app.py
```

默认监听 `http://localhost:8090/score`。

## 输入输出

请求：

```json
{
  "task":"analyze market trends",
  "agent":{
    "id":"analysis-001",
    "skills":["analysis","market"],
    "rank_features":{"success_rate":0.95,"latency":0.45,"cost":0.25}
  }
}
```

响应：

```json
{
  "score":0.79,
  "features":{
    "skill_match":1.0,
    "success_rate":0.95,
    "latency":0.45,
    "cost":0.25
  }
}
```
