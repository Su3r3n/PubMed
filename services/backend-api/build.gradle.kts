plugins {
	java
	id("org.springframework.boot") version "3.3.0"
	id("io.spring.dependency-management") version "1.1.5"
}

group = "com.biomed"
version = "0.0.1-SNAPSHOT"
description = "backend-api"

java {
	toolchain {
		languageVersion.set(JavaLanguageVersion.of(21))
	}
}

configurations {
	compileOnly {
		extendsFrom(configurations.annotationProcessor.get())
	}
}

repositories {
	mavenCentral()
}

dependencies {
	// 1. Web & REST API
	implementation("org.springframework.boot:spring-boot-starter-web")
	implementation("org.springframework.boot:spring-boot-starter-validation")

	// 2. База PostgreSQL (Spring Data JPA)
	implementation("org.springframework.boot:spring-boot-starter-data-jpa")
	runtimeOnly("org.postgresql:postgresql")

	// 3. Аналитическая база ClickHouse (JDBC Driver)
	implementation("com.clickhouse:clickhouse-jdbc:0.6.3:all")

	// 4. Кеширование (Redis)
	implementation("org.springframework.boot:spring-boot-starter-data-redis")
	implementation("org.apache.commons:commons-pool2")

	// 5. Swagger UI / OpenAPI (Интерактивная документация ручек)
	implementation("org.springdoc:springdoc-openapi-starter-webmvc-ui:2.5.0")

	// 6. Утилиты: Lombok (геттеры, сеттеры, логгер @Slf4j)
	compileOnly("org.projectlombok:lombok")
	annotationProcessor("org.projectlombok:lombok")

	// Тесты
	testImplementation("org.springframework.boot:spring-boot-starter-test")
	testRuntimeOnly("org.junit.platform:junit-platform-launcher")
}

tasks.withType<Test> {
	useJUnitPlatform()
}