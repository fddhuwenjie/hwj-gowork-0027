# curl 调用示例

## 创建区段
```bash
curl -X POST http://localhost:8080/sections \
  -H 'Content-Type: application/json' \
  -d '{"id":"S1","name":"京沪线K100-K120","start_mileage":100.0,"end_mileage":120.0}'
```

## 创建任务
```bash
curl -X POST http://localhost:8080/tasks \
  -H 'Content-Type: application/json' \
  -d '{"id":"T1","section_id":"S1"}'
```

## 添加读数
```bash
curl -X POST http://localhost:8080/tasks/T1/readings \
  -H 'Content-Type: application/json' \
  -d '{"mileage":101.0,"vertical":3.0,"lateral":2.0}'
```

## 提交任务
```bash
curl -X POST http://localhost:8080/tasks/T1/submit
```

## 创建复核
```bash
curl -X POST http://localhost:8080/tasks/T1/review \
  -H 'Content-Type: application/json' \
  -d '{"review_id":"R1"}'
```

## 完成复核（超限）
```bash
curl -X POST http://localhost:8080/reviews/R1/complete \
  -H 'Content-Type: application/json' \
  -d '{"conclusion":"over_limit"}'
```

## 关闭处置单
```bash
curl -X POST http://localhost:8080/disposals/D-R1/close
```

## 查询风险摘要
```bash
curl http://localhost:8080/sections/S1/risk-summary
```
