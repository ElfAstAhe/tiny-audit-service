package domain

// Константы, определяющие прикладные роли пользователей (RBAC) в системе аудита.
const (
	// RoleWriter предоставляет права на запись и регистрацию новых логов аудита.
	RoleWriter string = "audit-writer"

	// RoleReader предоставляет права на чтение, поиск и просмотр архивных записей аудита.
	RoleReader string = "audit-reader"

	// RoleAdmin предоставляет полные административные права на управление системой аудита.
	RoleAdmin string = "audit-admin"

	// RoleOps предоставляет эксплуатационные права для сопровождения и диагностики системы аудита (pprof, status).
	RoleOps string = "audit-ops"

	// RoleMonitoring предоставляет сервисные права для сбора метрик и телеметрии системы аудита.
	RoleMonitoring string = "audit-monitoring"

	// RoleDeveloper предоставляет права разработчиков на просмотр документации API (Swagger) и отладку.
	RoleDeveloper string = "audit-developer"
)
