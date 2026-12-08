# معايير حوكمة Modular Monolith والتطبيق الانتقائي لـ DDD

> [!WARNING]
> هذا الملف يصف **معايير الحوكمة المستهدفة**، وليس إثباتًا بأن النظام يلتزم بها حاليًا.
> راجع حالة التنفيذ الفعلية والضوابط المفتوحة في [ARCH-010](analysis/ARCHITECTURE_AUDIT_REPORT.md#arch-010--انحراف-حاد-بين-التوثيق-المعماري-والتنفيذ-الفعلي-documentation-to-code-drift)، وقارنها مع [جدول حالة الوحدات](analysis/MODULAR_MONOLITH_AND_DDD_MODULE_ANALYSIS.md#10-حالة-التنفيذ-الفعلية-implementation-status).

> **النطاق:** `sales_backend` (Go Modular Monolith)  
> **الهدف:** ضمان أن تكون حدود الوحدات حقيقية وقابلة للتحقق الآلي، لا مجرد مجلدات شكلية، مع تطبيق DDD حيث يوجد تعقيد تجاري يبرره.

---

## 1. القرار المعماري

يعتمد `sales_backend` على الجمع بين:

1. **Modular Monolith** لتنظيم التطبيق في وحدات مستقلة منطقيًا داخل وحدة نشر واحدة (مع فصل تشغيلي بين `cmd/api`, `cmd/worker`, `cmd/admin`).
2. **التطبيق الانتقائي والمدروس لـ DDD (Selective DDD)** لفهم مجال المبيعات ونمذجة قواعده وسلوكياته الدقيقة دون إغراق الوحدات البسيطة بأنماط معقدة لا حاجة لها.

### متى يُعتمد هذا التوجه؟

يجتمع هذا التوجه عندما يتحقق شرطان:

1. يحتوي النظام على عدة مجالات وظيفية تحتاج إلى الفصل والاستقلالية المنطقية (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, `integration`).
2. بعض هذه المجالات يحتوي قواعد عمل معقدة تتطلب نمذجة دقيقة (مثل: دورة حياة أمر البيع متعددة الأبعاد، سياسات الفوترة حسب التسليم أو الطلب، المرتجعات والإشعارات الدائنة، ومنع التعديل بعد الترحيل المحاسبي).

---

## 2. أين نطبق DDD وأين نكتفي بتصميم أبسط؟

| التصنيف | الوحدات | النهج المعتمد |
| :--- | :--- | :--- |
| **Core / Complex Domains** | `orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, `credit` | **DDD (Aggregates, Value Objects, Domain Events, State Machines, Domain Services)** لفرض القواعد الثابتة (Invariants) ومنع الحالات غير الصالحة |
| **Supporting / CRUD-centric** | `customers`, `catalog` | نموذج طبقي بسيط وواضح مع التحقق من المدخلات دون تعقيد Aggregates غير مبرر |
| **Integration & Cross-cutting** | `integration`, `audit`, `security` | عقود واضحة، Outbox/Inbox، وسياسات صلاحيات وتدقيق مستقلة |

**قاعدة حاكمة:** لا يُستخدم أي نمط من أنماط DDD إلا إذا كان يحمي قاعدة عمل حقيقية أو يعزل تعقيدًا فعليًا.

---

## 3. ضوابط Modular Monolith التسعة (آليات التطبيق في Go)

وجود مجلدات منفصلة لا يكفي لإثبات أن النظام Modular Monolith. يجب الالتزام بالضوابط التالية والتحقق منها آليًا:

| الضابط | المطلوب | آلية التطبيق والتحقق في Go |
| :--- | :--- | :--- |
| **1. Module Ownership** | لكل وحدة مسؤولية واضحة ومالك منطقي واحد | كل وحدة في `internal/modules/<module>` لها ملف `doc.go` يحدد نطاقها ومسؤوليتها |
| **2. Encapsulation** | إخفاء التفاصيل الداخلية للوحدة عن بقية الوحدات | وضع الكيانات الداخلية والمستودعات داخل `internal/modules/<module>/internal/` بحيث يمنع مترجم Go استيرادها من خارج الوحدة |
| **3. Public APIs** | تحديد الواجهات التي يمكن للوحدات الأخرى استهلاكها فقط | كشف العقود والـ Ports/Facades في جذر الوحدة `internal/modules/<module>` فقط (DTOs، أوامر، استعلامات، واجهات) |
| **4. Dependency Rules** | تحديد الوحدات المسموح بالاعتماد عليها لكل وحدة | مصفوفة اعتماديات موثقة (مثل: `invoicing` يقرأ عقود `orders`/`fulfillment` ولا يعتمد على `payments` مباشرة) |
| **5. Acyclic Dependencies** | منع دورات الاعتماد بين الوحدات | يفرضه مترجم Go على مستوى الحزم + فحص رسم الاعتماديات في CI؛ والتواصل العكسي يتم عبر **Domain Events** |
| **6. Data Ownership** | تحديد من يملك كل مجموعة بيانات | كل وحدة تملك جداولها في PostgreSQL (أو schema مخصصة)، ويُمنع أي استعلام SQL مباشر على جداول وحدة أخرى أو `JOIN` عابر للوحدات |
| **7. Integration Contracts** | تحديد عقود التفاعل والأحداث بين الوحدات ومع الخارج | عقود صريحة داخلية (Typed Events / Interfaces) وعقود خارجية موثقة في `integration` متوافقة مع `accountant_integration` |
| **8. Module Testing** | اختبار كل وحدة وحدودها بشكل مستقل | اختبارات وحدة واختبارات تكامل لكل وحدة عبر واجهتها العامة (`Public API`) دون كشف تفاصيلها الداخلية |
| **9. Architecture Tests** | اختبار الالتزام بالحدود آليًا في CI | اختبارات معمارية آلية (`go test` / `go list` / `depguard`) تفشل البناء عند خرق قواعد الاستيراد أو الوصول لجداول وحدة أخرى |

---

## 4. كيف تُنفّذ اختبارات المعمارية آليًا (Architecture Tests)؟

التنظيم المعماري يجب أن يكون **قابلًا للتحقق آليًا**، وليس مجرد اتفاق بين المطورين. في مشروع Go نعتمد ثلاث آليات إلزامية في خط الـ CI:

1. **فرض لغة Go عبر `internal/`:**  
   وضع تفاصيل التنفيذ والمستودعات (`postgres`, `domain` الداخلي) تحت `internal/modules/<name>/internal/...` يجعل أي استيراد غير مصرح به **خطأ ترجمة (Compile Error)** لا يمكن تجاوزه.
2. **اختبار اعتماديات الحزم (`Architecture Test`):**  
   إنشاء حزمة اختبار (مثل `tests/architecture/boundaries_test.go`) تستخدم `golang.org/x/tools/go/packages` أو `go list -json ./...` للتحقق آليًا من:
   - عدم استيراد أي وحدة لحزمة غير مصرح لها بها وفق مصفوفة الاعتماديات.
   - عدم استيراد `domain` لأي حزم بنية تحتية (`pgx`, `net/http`).
   - عدم اعتماد الوحدات التجارية على تفاصيل `integration` النقلية (`HTTP`/`Outbox`).
3. **فحص ملكية الجداول (SQL Boundary Check):**  
   التحقق في المراجعة والاختبارات من أن استعلامات كل وحدة لا تشير إلا إلى الجداول المملوكة لها، وأن أي بيانات مطلوبة من وحدة أخرى تُجلب عبر `Public API` الخاصة بها أو تُنسخ محليًا عبر الأحداث (`Read Model`).

### مالكو الجداول المعتمدون

| الوحدة | الجداول المملوكة |
| :--- | :--- |
| `customers` | `customers`, `customer_addresses` |
| `catalog` | `products`, `units_of_measure` |
| `pricing` | `discount_rules`, `price_lists`, `price_list_items` |
| `credit` | `credit_limits`, `credit_exposure_snapshots` |
| `orders` | `sales_orders`, `sales_order_lines`, `order_approvals` |
| `fulfillment` | `deliveries`, `delivery_lines` |
| `invoicing` | `sales_invoices`, `sales_invoice_lines`, `credit_notes`, `credit_note_lines`, `debit_notes`, `debit_note_lines` |
| `payments` | `payments`, `payment_allocations`, `refunds` |
| `returns` | `sales_returns`, `sales_return_lines` |

الاستثناء الوحيد للتحديثات عبر المعاملات هو تمرير الأوامر بواسطة الأحداث typed والمُرسَلة داخل المعاملة نفسها؛
في هذه الحالة يحدّث مالك الجدول بياناته ولا يكتب المستهلك في جدول المالك مباشرة.
