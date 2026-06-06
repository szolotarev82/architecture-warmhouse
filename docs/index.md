# Проектная работа

Данный материал предназначен для mkdocs и не является основой для оценки проетной работы (хотя по содержанию соответствует). Он имеет следующие отличие от базового README.md:

- устранены предупреждения линтера, связанные с использование жирного текста вместо заголовков для заданий. В результате, на локальном сайте mkdocs документ выглядит более структуированно
- C4 диаграммы помечены атрибутом puml для отображения в mkdocs

## Задание 1. Анализ и планирование

### 1. Описание функциональности монолитного приложения

#### Управление отоплением

- Пользователи могут удалённо включать/выключать отопление в своих домах
- Специалисты подключают реле отопления к системе

#### Мониторинг температуры

- Пользователи могут просматривать текущую температуру в своих домах через веб-интерфейс
- Система получает данные о температуре с датчиков, установленных в домах
- Специалисты подключают температурные датчики к системе

#### Управление пользователями

- Администраторы управляют аккаунтами пользователей, специалистов и других администраторов в системе

### 2. Анализ архитектуры монолитного приложения

- Язык программирования: Go
- База данных: PostgreSQL
- Архитектура: Монолитная, все компоненты системы (обработка запросов, бизнес-логика, работа с данными) находятся в рамках одного приложения
- Взаимодействие: Синхронное, запросы обрабатываются последовательно
- Масштабируемость: Ограничена, так как:
-- в системе жестко прошиты типы поддерживаемых устройств
-- невозможно подключение устройств других производителей
-- каждое подключение сопровождается выездом специалиста
-- каждый пользователь регистрируется в системе специалистом
- Развертывание: Требует остановки всего приложения.

### 3. Определение доменов и границы контекстов

**Управление умным домом (Smart Home Management)** — центральная бизнес‑ценность SaaS‑платформы, основной домен. Объединяет все функции для автоматизации, контроля устройств и обработки событий.

#### Поддомены и вспомогательные домены

1. **Аутентификация и авторизация** — обеспечение безопасного доступа пользователей и устройств к системе.
2. **Управление пользователями и устройствами** — работа с учётными записями, профилями и привязкой устройств.
3. **Датчики** — приём, хранение и анализ данных с датчиков, отправка им команд
4. **Автоматизация** — настройка и выполнение правил автоматизации на основе событий.
5. **Видеонаблюдение** — управление камерами, анализ видеопотока, запись и хранение видео.

#### Ограниченные контексты (Bounded Contexts)

##### Authentication and authorization

- аутентификация пользователей и устройств;
- управление сессиями и токенами доступа

##### User Management

- создание и редактирование учётных записей;
- управление профилями;
- привязка устройств к учётным записям.

##### Sensor

- приём данных телеметрии от датчиков;
- отправка команд управления датчикам;

##### Automation

- создание и хранение сценариев автоматизации;
- отслеживание событий для запуска правил;
- генерация команд на основе правил.

##### Surveillance

- приём видеопотока с камер;
- анализ видео (обнаружение движения и т. д.);
- управление записью видео.

### **4. Проблемы монолитного решения**

1. **Единая точка отказа**  
   Падение монолита приводит к полному выходу системы из строя: пользователи не могут управлять отоплением и просматривать данные о температуре.

2. **Сложности масштабирования**  
   Нельзя масштабировать отдельные компоненты (например, модуль опроса датчиков) — приходится наращивать мощности всего приложения, даже если нагрузка ложится только на часть функционала.

3. **Долгие и рискованные обновления**  
   Любое изменение требует полного переразвёртывания системы. Ошибка в незначительном модуле может нарушить работу критически важных функций (например, управления отоплением).

4. **Запутанность кодовой базы**  
   По мере роста функционала усложняются связи между модулями. Разработчикам нужно понимать всю систему целиком, чтобы безопасно внести даже локальное изменение. Это замедляет разработку и повышает вероятность ошибок.

5. **Проблемы с производительностью из‑за синхронного взаимодействия**  
   Блокирующие вызовы (опрос датчиков, отправка команд) занимают потоки выполнения. При росте числа устройств сервер может исчерпать пул потоков и перестать отвечать.

6. **Нагрузка на единую БД**  
   Все модули обращаются к одной базе данных, создавая конкуренцию за ресурсы. Длительные запросы (например, построение отчётов) блокируют короткие операции (установка целевой температуры).

7. **Ограниченная технологическая гибкость**  
   Вся система привязана к одному стеку технологий (Go, PostgreSQL). Невозможно использовать специализированные решения для отдельных задач (например, NoSQL для временных рядов температуры или инструменты для асинхронной обработки).

8. **Высокие операционные издержки при масштабировании бизнеса**  
   Модель подключения через выезд специалиста масштабируется линейно: для обслуживания большего числа домов нужно нанимать больше специалистов, а не автоматизировать процессы.

9. **Низкая отказоустойчивость**  
    Ошибка или зависание в одном модуле (например, при опросе неисправного датчика) может парализовать другие части системы (аутентификацию, управление отоплением) из‑за отсутствия изоляции компонентов.

### 5. Визуализация контекста системы — диаграмма С4

```puml
@startuml C4_Context
!include <c4/C4_Context>

Person(user, "Пользователь", "Управляет отоплением, проверяет температуру")
Person(specialist, "Специалист по подключению", "Выезжает для установки и подключения оборудования")
System(smart_home, "Система умного дома", "Монолит на Go с Postgres. Синхронное управление отоплением и получение данных о температуре")
System_Ext(sensors, "Датчики температуры и отопления", "Физические устройства в доме")

Rel(user, smart_home, "Управление отоплением, просмотр температуры")
Rel(specialist, smart_home, "Регистрация нового оборудования, регистрация пользователя")
Rel(smart_home, sensors, "Отправка команд на отопление, запрос температуры")
@enduml
```

## Задание 2. Проектирование микросервисной архитектуры

### Диаграмма контейнеров (Containers)

```puml
@startuml C4-Containers
title C4 Container Diagram: Умный дом SaaS


!include <c4/c4_container>


Person(user, "Владелец дома", "Пользователь системы: управляет устройствами, настраивает сценарии, просматривает данные с датчиков и камер")

System_Ext(sensors, "Датчики", "Различные типы: движения, температуры, протечки, дыма и т. д.", "Физические устройства в доме")
System_Ext(cameras, "Камеры видеонаблюдения", "IP‑камеры с поддержкой RTSP/HLS", "Физические устройства в доме")

Container(web_app, "Веб‑приложение", "React, Microfrontends", "Единый интерфейс с модулями для разных функций")
Container(api_gateway, "API Gateway", "Spring Cloud Gateway/Kong", "Единая точка входа, маршрутизация запросов, аутентификация, ограничение частоты запросов")
Container(auth_service, "Auth Service", "Spring Boot, JWT", "Аутентификация пользователей и устройств, выдача токенов доступа")
Container(user_service, "User Service", "Spring Boot", "Управление учётными записями пользователей, профилями, правами доступа, привязкой устройств")
Container(sensor_service, "Sensor Service", "Spring Boot", "Приём данных с датчиков, отправка команд управления, сохранение телеметрии")
Container(automation_service, "Automation Engine", "Spring Boot, Drools", "Обработка правил автоматизации, генерация команд на основе событий")
Container(surveillance_service, "Surveillance Service", "Go, RTSP/HLS", "Управление камерами, запись и анализ видеопотока")
ContainerDb(db_automation, "База данных автоматизации", "PostgreSQL", "Хранит сценарии автоматизации, правила, триггеры и историю выполнения")
Container(event_bus, "Event Bus", "Kafka/RabbitMQ", "Асинхронный обмен сообщениями между компонентами")
ContainerDb(db_auth, "База аутентификации", "PostgreSQL", "Хранит хэши паролей, активные токены, ключи аутентификации")
ContainerDb(db_users, "База пользователей", "PostgreSQL", "Объединённое хранилище: данных пользователей (профили, настройки, права); информации об устройствах (сертификаты, права доступа, статус, метаданные)")
ContainerDb(db_telemetry, "База телеметрии", "TimescaleDB", "Хранит временные ряды данных с датчиков")
Container(file_storage, "Файловое хранилище", "MinIO", "Хранит видеофайлы с камер наблюдения")

' Связи между компонентами
Rel(user, web_app, "Использует веб‑интерфейс")

Rel(web_app, api_gateway, "Отправляет HTTP‑запросы через API")

Rel(api_gateway, auth_service, "Маршрутизирует запросы аутентификации")
Rel(api_gateway, user_service, "Маршрутизирует запросы управления пользователями")
Rel(api_gateway, sensor_service, "Маршрутизирует запросы к датчикам")
Rel(api_gateway, automation_service, "Маршрутизирует запросы автоматизации")
Rel(api_gateway, surveillance_service, "Маршрутизирует запросы к камерам")

Rel(sensors, auth_service, "Проходит аутентификацию перед отправкой данных (сертификат/токен)")
Rel(auth_service, sensors, "Предоставляет токен доступа после успешной аутентификации")
Rel(sensors, sensor_service, "Передаёт данные и получает команды")

Rel(cameras, auth_service, "Проходит аутентификацию перед передачей видеопотока (сертификат/токен)")
Rel(auth_service, cameras, "Предоставляет токен доступа после успешной аутентификации")
Rel(cameras, surveillance_service, "Передаёт видеопоток после авторизации")

Rel(auth_service, db_auth, "Проверяет учётные данные, управляет токенами")
Rel(user_service, db_users, "Читает и записывает данные пользователей и устройств, управляет профилями и правами")
Rel(sensor_service, db_telemetry, "Сохраняет телеметрию датчиков")
Rel(sensor_service, event_bus, "Публикует события от датчиков")

Rel(automation_service, db_automation, "Читает сценарии автоматизации и правила")
Rel(automation_service, event_bus, "Подписывается на события, генерирует команды автоматизации")

Rel(surveillance_service, file_storage, "Сохраняет видеофайлы")
Rel(surveillance_service, event_bus, "Публикует события (например, «обнаружено движение в зоне А»)")

@enduml

```

### Диаграмма компонентов (Components)

```puml
@startuml C4-Component
title C4 Component Diagram: Умный дом SaaS


!include <c4/c4_component>

Person(user, "Владелец дома", "Пользователь системы")


Container_Boundary(web_app, "Веб‑приложение") {
  Component(ui_dashboard, "UI: Панель управления", "React", "Отображение статуса устройств и данных")
  Component(ui_automation, "UI: Сценарии автоматизации", "React", "Настройка правил и триггеров")
  Component(ui_monitoring, "UI: Мониторинг", "React", "Просмотр данных с датчиков и видеопотока")
}

Component(api_gateway, "API Gateway", "Spring Cloud Gateway", "Маршрутизация запросов, аутентификация")


Container_Boundary(auth_service, "Auth Service") {
  Component(auth_controller, "Auth Controller", "Spring MVC", "Обрабатывает запросы аутентификации")
  Component(token_manager, "Token Manager", "JWT", "Выдача и проверка токенов доступа")
}

Container_Boundary(user_service, "User Service") {
  Component(user_controller, "User Controller", "Spring MVC", "API для управления пользователями")
  Component(profile_manager, "Profile Manager", "Spring Service", "Управление профилями и настройками")
  Component(device_linker, "Device Linker", "Spring Service", "Привязка устройств к учётным записям")
}

Container_Boundary(sensor_service, "Sensor Service") {
  Component(sensor_controller, "Sensor Controller", "Spring MVC", "Приём данных от датчиков")
  Component(telemetry_processor, "Telemetry Processor", "Spring Service", "Обработка и нормализация данных")
  Component(command_sender, "Command Sender", "Spring Service", "Отправка команд управления датчикам")
}

Container_Boundary(automation_service, "Automation Engine") {
  Component(rule_engine, "Rule Engine", "Drools", "Выполнение правил автоматизации")
  Component(trigger_monitor, "Trigger Monitor", "Spring Service", "Отслеживание событий для запуска правил")
  Component(action_executor, "Action Executor", "Spring Service", "Выполнение команд по правилам")
}

Container_Boundary(surveillance_service, "Surveillance Service") {
  Component(stream_handler, "Stream Handler", "Go", "Приём и обработка видеопотока")
  Component(motion_detector, "Motion Detector", "OpenCV", "Анализ видео на движение")
  Component(recording_manager, "Recording Manager", "Go Service", "Управление записью видео")
}

Component(event_bus, "Event Bus", "Kafka/RabbitMQ", "Асинхронный обмен сообщениями")

ComponentDb(db_auth, "База аутентификации", "PostgreSQL", "Хранит учётные данные и токены")
ComponentDb(db_users, "База пользователей", "PostgreSQL", "Данные пользователей и устройств")
ComponentDb(db_automation, "База данных автоматизации", "PostgreSQL", "Правила, триггеры, история")
ComponentDb(db_telemetry, "База телеметрии", "TimescaleDB", "Временные ряды данных с датчиков")
Component(file_storage, "Файловое хранилище", "MinIO", "Видеофайлы с камер")

System_Ext(sensors, "Датчики", "Физические устройства в доме")
System_Ext(cameras, "Камеры видеонаблюдения", "IP‑камеры с поддержкой RTSP/HLS")

Rel(user, ui_dashboard, "Использует веб‑интерфейс")
Rel(ui_dashboard, api_gateway, "Отправляет HTTP‑запросы")
Rel(api_gateway, auth_controller, "Маршрутизирует запросы аутентификации")
Rel(auth_controller, db_auth, "Проверяет учётные данные")
Rel(token_manager, user, "Выдаёт JWT‑токен")

Rel(api_gateway, user_controller, "Маршрутизирует запросы управления пользователями")
Rel(user_controller, profile_manager, "Обрабатывает операции с профилями")
Rel(profile_manager, db_users, "Читает/записывает данные пользователей")

Rel(sensors, sensor_controller, "Передаёт данные телеметрии")
Rel(telemetry_processor, db_telemetry, "Сохраняет данные с датчиков")
Rel(sensor_controller, event_bus, "Публикует события от датчиков")

Rel(trigger_monitor, event_bus, "Подписывается на события")
Rel(rule_engine, trigger_monitor, "Определяет правила для событий")
Rel(action_executor, command_sender, "Отправляет команды по правилам автоматизации")
Rel(command_sender, sensors, "Передаёт команды управления")

Rel(cameras, stream_handler, "Передаёт видеопоток")
Rel(stream_handler, motion_detector, "Анализирует видео на движение")
Rel(motion_detector, event_bus, "Публикует событие «Обнаружено движение»")
Rel(recording_manager, file_storage, "Сохраняет видеофайлы")

@enduml

```

### Диаграмма кода (Code)

```puml
@startuml c4-Code-SensorService

class Sensor {
  +UUID id <<PK>>
  +String name
  +String type
  +String status
  +String location
  +String manufacturer
  +String model
  +String firmwareVersion
  +String macAddress <<UNIQUE>>
  +String ipAddress
  +Timestamp lastSeen
  +Timestamp createdAt
  +Timestamp updatedAt
  +SensorStatus checkHealth()
  +boolean updateFirmware(String version)
}

class SensorType {
  +String type <<PK>>
  +String description
  +String measurementUnit
  +BigDecimal minValue
  +BigDecimal maxValue
}

class TelemetryData {
  +UUID id <<PK>>
  +UUID sensorId <<FK>>
  +Timestamp timestamp
  +BigDecimal value
  +JSON rawData
  +String quality
}

class SensorCommand {
  +UUID id <<PK>>
  +UUID sensorId <<FK>>
  +String commandType
  +JSON parameters
  +String status
  +Timestamp sentAt
  +Timestamp executedAt
  +String response
  +CommandResult sendCommand()
}

Sensor "1" -- "1" SensorType : относится к типу
Sensor "1" -- "0..*" TelemetryData : генерирует данные
Sensor "1" -- "0..*" SensorCommand : получает команды

@enduml

```

## Задание 3. Разработка ER-диаграммы

```puml
@startuml ER_SensorService

entity Sensor {
  * id : UUID <<PK>>
  * name : String
  * type : String
  * status : String
  * location : String
  * manufacturer : String
  * model : String
  * firmwareVersion : String
  * macAddress : String <<UNIQUE>>
  * ipAddress : String
  * lastSeen : Timestamp
  * createdAt : Timestamp
  * updatedAt : Timestamp
}

entity SensorType {
  * type : String <<PK>>
  * description : String
  * measurementUnit : String
  * minValue : BigDecimal
  * maxValue : BigDecimal
}

entity TelemetryData {
  * id : UUID <<PK>>
  * sensorId : UUID <<FK>>
  * timestamp : Timestamp
  * value : BigDecimal
  * rawData : JSON
  * quality : String
}

entity SensorCommand {
  * id : UUID <<PK>>
  * sensorId : UUID <<FK>>
  * commandType : String
  * parameters : JSON
  * status : String
  * sentAt : Timestamp
  * executedAt : Timestamp
  * response : String
}

Sensor ||--o{ SensorType : имеет тип
Sensor ||--o{ TelemetryData : генерирует
Sensor ||--o{ SensorCommand : получает команды

@enduml

```

## Задание 4. Создание и документирование API

### 1. Тип API

Запросы от API Gateway к внутренним сервисам будут по REST HTTP. А взаимодействие между внутренними сервисами по событиям. Это позволит снизить вероятность ошибок при внутренних коммуникациях, а также уменьшит время реакции на события.

### 2. Документация API

- [Ссылка на OpenAPI для сервиса датчиков](docs/spec/sensor-openapi.yml)
- [Ссылка на OpenAPI для сервиса аутентификации](docs/spec/auth-openapi.yml)
- [Ссылка на OpenAPI для сервиса единого входа](docs/spec/gateway-openapi.yml)
- [Ссылка на OpenAPI для сервиса видеонаблюдения](docs/spec/surv-openapi.yml)
- [Ссылка на OpenAPI для сервиса пользователей](docs/spec/user-openapi.yml)
- [Ссылка на AsyncAPI для событий](docs/spec/asyncapi.yml)

## Задание 5. Работа с docker и docker-compose

Задание выполнено, сервис размещен в ./apps/temperature_api.
При первоначальном запуске с исходным init.sql происходила ошибка, что база smarthome ужe создана. Поэтому пришлось подправить скрипт.
Также вместо одной "ручки" пришлось сделать 2 (температура по ID датчика, температура по локации), чтобы все работало. Хотя в задании была описана одна (температура по локации).
