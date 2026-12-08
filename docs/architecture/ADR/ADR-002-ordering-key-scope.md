# ADR-002: نطاق ordering_key لعزل الأحداث

- **الحالة:** مقبول
- **التاريخ:** 2026-12-08

## القرار

يولد `sales_backend` كل مفتاح ترتيب بالصورة الإلزامية:

```text
{tenant_id}:{company_id}:sales:{aggregate_id}
```

ولا يستخدم أي قيمة بطول يتجاوز `maxOrderingKeyLength` في `accountant_integration`.

في مستودع المحاسبة يجب تقييد مقارنة آخر حدث بـ:

```sql
prior.tenant_id = q.tenant_id
AND prior.company_id = q.company_id
AND prior.source_system = q.source_system
AND prior.ordering_key = q.ordering_key
```

ويضاف فهرس PostgreSQL مركب على:

```text
(tenant_id, company_id, source_system, ordering_key, received_at, event_id)
```

## السبب

مفتاح الترتيب الذي لا يقيد بنطاق المستأجر والشركة ونظام المصدر يمكن أن يربط أحداثًا غير مترابطة ويؤثر في حياة الحدث.

## الالتزام

كل حدث صادر من sales يجب اجتياز فحص تنسيق المفتاح وطول الحد الأقصى قبل الإدراج في transactional outbox.
