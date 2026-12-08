# مراجع DDD وModular Monolith والمعمارية النظيفة

تجمع هذه الوثيقة المصادر الرسمية والموثوقة المعتمدة في تصميم `sales_backend` بوصفه **Modular Monolith** بلغة Go مع تطبيق انتقائي ومدروس لـ **Domain-Driven Design (DDD)** ومعمارية **Hexagonal / Clean**.

---

## 1. مراجع Microsoft الرسمية (المعمارية وDDD)

| المرجع | الرابط | كيف نستخدمه في `sales_backend`؟ |
| :--- | :--- | :--- |
| **Microsoft – Common Web Application Architectures** | [Common Web Application Architectures](https://learn.microsoft.com/en-us/dotnet/architecture/modern-web-apps-azure/common-web-application-architectures) | المقارنة بين Monolith وClean Architecture وتطبيق قاعدة الاعتماد للداخل (Dependency Inversion) داخل الوحدات المعقدة |
| **Microsoft – Use Domain Analysis to Model Microservices** | [Use Domain Analysis to Model Microservices](https://learn.microsoft.com/en-us/azure/architecture/microservices/model/domain-analysis) | تحليل المجال التجاري (O2C) واستخراج Subdomains وتصنيفها إلى Core وSupporting وGeneric |
| **Microsoft – Identify Microservice Boundaries** | [Identify Microservice Boundaries](https://learn.microsoft.com/en-us/azure/architecture/microservices/model/microservice-boundaries) | تحديد حدود الوحدات (Bounded Contexts) بناءً على تماسك قواعد العمل وملكية البيانات وليس على حجم الكود |
| **Microsoft – Use Tactical DDD** | [Use Tactical DDD](https://learn.microsoft.com/en-us/azure/architecture/microservices/model/tactical-ddd) | تطبيق الأنماط التكتيكية (Entities, Value Objects, Aggregates, Domain Events, Domain Services) في الوحدات ذات التعقيد التجاري العالي |
| **Microsoft – Designing a DDD-oriented Microservice** | [Designing a DDD-oriented Microservice](https://learn.microsoft.com/en-us/dotnet/architecture/microservices/microservice-ddd-cqrs-patterns/ddd-oriented-microservice) | فصل طبقة التطبيق (Application Layer) عن طبقة المجال (Domain Layer) والبنية التحتية (Infrastructure) |
| **Microsoft – Designing a Microservice Domain Model** | [Designing a Microservice Domain Model](https://learn.microsoft.com/en-us/dotnet/architecture/microservices/microservice-ddd-cqrs-patterns/microservice-domain-model) | حماية الثوابت (Invariants) داخل الـ Aggregate Root ومنع تسرب منطق المجال إلى طبقة البيانات |

---

## 2. مراجع Modular Monolith والتحقق الآلي من الحدود

| المرجع | الرابط | كيف نستخدمه في `sales_backend`؟ |
| :--- | :--- | :--- |
| **Spring – Modulith Fundamentals** | [Modulith Fundamentals](https://docs.spring.io/spring-modulith/reference/fundamentals.html) | مفهوم Application Modules، وإخفاء التفاصيل الداخلية، والتواصل عبر واجهات عامة صريحة وأحداث مجال، رغم أن التنفيذ في مشروعنا بلغة Go |
| **Spring – Verifying Application Module Structure** | [Verifying Application Module Structure](https://docs.spring.io/spring-modulith/reference/verification.html) | مبدأ أن حدود الوحدات وغياب الدورات الاعتمادية يجب أن تُختبر **آليًا** في CI (ونقابله في Go عبر `internal/` واختبارات `go/packages` أو `go list`) |

---

## 3. مراجع تأسيسية مكملة (Hexagonal, Bounded Context, Go)

| المفهوم / المرجع | المصدر | التطبيق في `sales_backend` |
| :--- | :--- | :--- |
| **Hexagonal Architecture (Ports & Adapters)** | Alistair Cockburn – Hexagonal Architecture | عزل منطق المجال والتطبيق في المركز وتمرير كل تفاعل خارجي (PostgreSQL, HTTP, `accountant_integration`) عبر Ports وAdapters |
| **Bounded Context & Ubiquitous Language** | Eric Evans (*Domain-Driven Design*) & Martin Fowler ([Bounded Context](https://martinfowler.com/bliki/BoundedContext.html)) | منع تضخم نموذج واحد لكل المبيعات؛ مثلًا "الطلب" في `orders` يختلف عن "الشحنة" في `fulfillment` وعن "المستند المالي" في `invoicing` |
| **Go Internal Packages** | Go Official Docs ([Go 1.4 Internal Packages](https://go.dev/doc/go1.4#internalpackages)) | آلية لغة Go الصارمة لفرض Encapsulation على مستوى المترجم عبر `internal/modules/<module>/internal/` |

---

## 4. خلاصة الربط بمشروع `sales_backend`

1. **Bounded Contexts** ← تحدد **حدود الوحدات** في الـ Modular Monolith.
2. **Tactical DDD** ← يُطبق **انتقائيًا** داخل الوحدات المعقدة فقط (`orders`, `fulfillment`, `invoicing`, `payments`, `returns`, `pricing`, `credit`).
3. **Hexagonal Architecture** ← تنظم **الداخل** لكل وحدة معقدة بحيث لا يعتمد Domain على PostgreSQL أو HTTP.
4. **Architecture Tests** ← تضمن **بقاء الحدود حقيقية** عبر اختبارات آلية في Go تمنع الدورات والوصول غير المصرح به.
