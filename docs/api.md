# 轨道几何测量复核服务 API 文档

所有接口返回 JSON，编码为 UTF-8。

## 创建区段

`POST /sections`

请求体：
```json
{"id":"S1","name":"京沪线K100-K120","start_mileage":100.0,"end_mileage":120.0}
```

响应 `201 Created`：区段对象。

## 创建测量任务

`POST /tasks`

请求体：
```json
{"id":"T1","section_id":"S1"}
```

响应 `201 Created`：任务对象。

## 添加读数

`POST /tasks/{task_id}/readings`

请求体：
```json
{"mileage":101.5,"vertical":3.2,"lateral":2.1}
```

约束：里程必须在区段范围内且严格递增；任务提交后不可修改。

响应 `204 No Content`。

## 提交任务

`POST /tasks/{task_id}/submit`

任务必须存在读数且状态为 `recording`。提交后版本号生成，状态变为 `submitted`。

响应 `200 OK`：任务对象。

## 创建复核批次

`POST /tasks/{task_id}/review`

请求体：
```json
{"review_id":"R1"}
```

任务必须为 `submitted` 状态，复核记录任务版本。

响应 `201 Created`：复核批次对象。

## 完成复核

`POST /reviews/{review_id}/complete`

请求体：
```json
{"conclusion":"over_limit"}   // 或 "passed"
```

若 `over_limit`，根据读数计算超限等级并生成处置单。版本不匹配时返回错误。

响应 `200 OK`：复核批次对象。

## 关闭处置单

`POST /disposals/{disposal_id}/close`

处置单必须为 `open` 状态。

响应 `204 No Content`。

## 查询区段风险摘要

`GET /sections/{section_id}/risk-summary`

响应：
```json
{
  "section_id":"S1",
  "highest_open_level":"minor",
  "latest_measurement_time":"2025-01-01T00:00:00Z",
  "open_disposal_count":1
}
```
