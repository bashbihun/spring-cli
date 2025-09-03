// internal/templates/templates.go
package templates

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
)

// Engine handles template rendering
type Engine struct {
	templates map[string]*template.Template
}

// NewEngine creates a new template engine
func NewEngine() *Engine {
	engine := &Engine{
		templates: make(map[string]*template.Template),
	}
	engine.loadTemplates()
	return engine
}

// loadTemplates loads all templates
func (e *Engine) loadTemplates() {
	// Template functions
	funcMap := template.FuncMap{
		"contains": func(slice []string, item string) bool {
			for _, s := range slice {
				if s == item {
					return true
				}
			}
			return false
		},
		"title": strings.Title,
		"lower": strings.ToLower,
		"upper": strings.ToUpper,
	}

	// Load Maven template
	e.templates["pom.xml"] = template.Must(template.New("pom.xml").Funcs(funcMap).Parse(pomTemplate))

	// Load Gradle template
	e.templates["build.gradle"] = template.Must(template.New("build.gradle").Funcs(funcMap).Parse(gradleTemplate))

	// Load Java application template
	e.templates["Application.java"] = template.Must(template.New("Application.java").Funcs(funcMap).Parse(applicationTemplate))

	// Load properties template
	e.templates["application.properties"] = template.Must(template.New("application.properties").Funcs(funcMap).Parse(propertiesTemplate))

	// Load application.yml template
	e.templates["application.yml"] = template.Must(template.New("application.yml").Funcs(funcMap).Parse(ymlTemplate))

	// Load test template
	e.templates["ApplicationTests.java"] = template.Must(template.New("ApplicationTests.java").Funcs(funcMap).Parse(testTemplate))

	// Load gitignore template
	e.templates[".gitignore"] = template.Must(template.New(".gitignore").Funcs(funcMap).Parse(gitignoreTemplate))

	// Load README template
	e.templates["README.md"] = template.Must(template.New("README.md").Funcs(funcMap).Parse(readmeTemplate))
}

// Render renders a template with given data
func (e *Engine) Render(templateName string, data interface{}) (string, error) {
	tmpl, exists := e.templates[templateName]
	if !exists {
		return "", fmt.Errorf("template %s not found", templateName)
	}

	var buf bytes.Buffer
	err := tmpl.Execute(&buf, data)
	if err != nil {
		return "", fmt.Errorf("failed to render template %s: %w", templateName, err)
	}

	return buf.String(), nil
}

// GetDependencyArtifact maps dependency name to Maven/Gradle artifact
func GetDependencyArtifact(dep string) map[string]string {
	dependencies := map[string]map[string]string{
		"web": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-web",
		},
		"data-jpa": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-data-jpa",
		},
		"security": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-security",
		},
		"actuator": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-actuator",
		},
		"devtools": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-devtools",
			"scope":      "runtime",
		},
		"lombok": {
			"groupId":    "org.projectlombok",
			"artifactId": "lombok",
			"scope":      "provided",
		},
		"mysql": {
			"groupId":    "com.mysql",
			"artifactId": "mysql-connector-j",
			"scope":      "runtime",
		},
		"postgresql": {
			"groupId":    "org.postgresql",
			"artifactId": "postgresql",
			"scope":      "runtime",
		},
		"h2": {
			"groupId":    "com.h2database",
			"artifactId": "h2",
			"scope":      "runtime",
		},
		"redis": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-data-redis",
		},
		"mongodb": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-data-mongodb",
		},
		"kafka": {
			"groupId":    "org.springframework.kafka",
			"artifactId": "spring-kafka",
		},
		"validation": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-validation",
		},
		"mail": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-mail",
		},
		"thymeleaf": {
			"groupId":    "org.springframework.boot",
			"artifactId": "spring-boot-starter-thymeleaf",
		},
	}

	if artifact, exists := dependencies[dep]; exists {
		return artifact
	}
	return map[string]string{}
}

// Template definitions
const pomTemplate = `<?xml version="1.0" encoding="UTF-8"?>
<project xmlns="http://maven.apache.org/POM/4.0.0"
         xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
         xsi:schemaLocation="http://maven.apache.org/POM/4.0.0 https://maven.apache.org/xsd/maven-4.0.0.xsd">
    <modelVersion>4.0.0</modelVersion>
    <parent>
        <groupId>org.springframework.boot</groupId>
        <artifactId>spring-boot-starter-parent</artifactId>
        <version>{{.SpringBootVersion}}</version>
        <relativePath/>
    </parent>
    <groupId>{{.GroupID}}</groupId>
    <artifactId>{{.ArtifactID}}</artifactId>
    <version>0.0.1-SNAPSHOT</version>
    <name>{{.ProjectName}}</name>
    <description>{{.Description}}</description>
    <properties>
        <java.version>{{.JavaVersion}}</java.version>
    </properties>
    <dependencies>
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter</artifactId>
        </dependency>
        {{range .Dependencies}}
        {{$artifact := GetDependencyArtifact .}}
        {{if $artifact.groupId}}
        <dependency>
            <groupId>{{$artifact.groupId}}</groupId>
            <artifactId>{{$artifact.artifactId}}</artifactId>
            {{if $artifact.scope}}<scope>{{$artifact.scope}}</scope>{{end}}
        </dependency>
        {{end}}
        {{end}}
        <dependency>
            <groupId>org.springframework.boot</groupId>
            <artifactId>spring-boot-starter-test</artifactId>
            <scope>test</scope>
        </dependency>
    </dependencies>

    <build>
        <plugins>
            <plugin>
                <groupId>org.springframework.boot</groupId>
                <artifactId>spring-boot-maven-plugin</artifactId>
                {{if contains .Dependencies "lombok"}}
                <configuration>
                    <excludes>
                        <exclude>
                            <groupId>org.projectlombok</groupId>
                            <artifactId>lombok</artifactId>
                        </exclude>
                    </excludes>
                </configuration>
                {{end}}
            </plugin>
        </plugins>
    </build>
</project>`

const gradleTemplate = `plugins {
    id 'org.springframework.boot' version '{{.SpringBootVersion}}'
    id 'io.spring.dependency-management' version '1.1.4'
    id 'java'
}

group = '{{.GroupID}}'
version = '0.0.1-SNAPSHOT'
sourceCompatibility = '{{.JavaVersion}}'

configurations {
    compileOnly {
        extendsFrom annotationProcessor
    }
}

repositories {
    mavenCentral()
}

dependencies {
    implementation 'org.springframework.boot:spring-boot-starter'
    {{range .Dependencies}}
    {{if eq . "web"}}implementation 'org.springframework.boot:spring-boot-starter-web'{{end}}
    {{if eq . "data-jpa"}}implementation 'org.springframework.boot:spring-boot-starter-data-jpa'{{end}}
    {{if eq . "security"}}implementation 'org.springframework.boot:spring-boot-starter-security'{{end}}
    {{if eq . "actuator"}}implementation 'org.springframework.boot:spring-boot-starter-actuator'{{end}}
    {{if eq . "devtools"}}developmentOnly 'org.springframework.boot:spring-boot-devtools'{{end}}
    {{if eq . "lombok"}}
    compileOnly 'org.projectlombok:lombok'
    annotationProcessor 'org.projectlombok:lombok'
    {{end}}
    {{if eq . "mysql"}}runtimeOnly 'com.mysql:mysql-connector-j'{{end}}
    {{if eq . "postgresql"}}runtimeOnly 'org.postgresql:postgresql'{{end}}
    {{if eq . "h2"}}runtimeOnly 'com.h2database:h2'{{end}}
    {{if eq . "redis"}}implementation 'org.springframework.boot:spring-boot-starter-data-redis'{{end}}
    {{if eq . "mongodb"}}implementation 'org.springframework.boot:spring-boot-starter-data-mongodb'{{end}}
    {{if eq . "kafka"}}implementation 'org.springframework.kafka:spring-kafka'{{end}}
    {{if eq . "validation"}}implementation 'org.springframework.boot:spring-boot-starter-validation'{{end}}
    {{if eq . "mail"}}implementation 'org.springframework.boot:spring-boot-starter-mail'{{end}}
    {{if eq . "thymeleaf"}}implementation 'org.springframework.boot:spring-boot-starter-thymeleaf'{{end}}
    {{end}}
    testImplementation 'org.springframework.boot:spring-boot-starter-test'
    {{if contains .Dependencies "security"}}
    testImplementation 'org.springframework.security:spring-security-test'
    {{end}}
}

tasks.named('test') {
    useJUnitPlatform()
}`

const applicationTemplate = `package {{.PackageName}};

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

@SpringBootApplication
public class {{.GetClassName}} {

    public static void main(String[] args) {
        SpringApplication.run({{.GetClassName}}.class, args);
    }
}`

const testTemplate = `package {{.PackageName}};

import org.junit.jupiter.api.Test;
import org.springframework.boot.test.context.SpringBootTest;

@SpringBootTest
class {{.GetClassName}}Tests {

    @Test
    void contextLoads() {
    }
}`

const propertiesTemplate = `# Application configuration
server.port=8080
spring.application.name={{.ProjectName}}

# Database configuration
{{if contains .Dependencies "data-jpa"}}
{{if contains .Dependencies "h2"}}
# H2 Database (in-memory)
spring.datasource.url=jdbc:h2:mem:testdb
spring.datasource.driver-class-name=org.h2.Driver
spring.datasource.username=sa
spring.datasource.password=password
spring.jpa.database-platform=org.hibernate.dialect.H2Dialect
spring.h2.console.enabled=true
spring.jpa.hibernate.ddl-auto=update
spring.jpa.show-sql=true
{{else if contains .Dependencies "mysql"}}
# MySQL Database
spring.datasource.url=jdbc:mysql://localhost:3306/{{.ProjectName}}?useSSL=false&serverTimezone=UTC
spring.datasource.username=root
spring.datasource.password=password
spring.datasource.driver-class-name=com.mysql.cj.jdbc.Driver
spring.jpa.hibernate.ddl-auto=update
spring.jpa.show-sql=true
spring.jpa.properties.hibernate.dialect=org.hibernate.dialect.MySQL8Dialect
{{else if contains .Dependencies "postgresql"}}
# PostgreSQL Database
spring.datasource.url=jdbc:postgresql://localhost:5432/{{.ProjectName}}
spring.datasource.username=postgres
spring.datasource.password=password
spring.datasource.driver-class-name=org.postgresql.Driver
spring.jpa.hibernate.ddl-auto=update
spring.jpa.show-sql=true
spring.jpa.properties.hibernate.dialect=org.hibernate.dialect.PostgreSQLDialect
{{else}}
# Default H2 configuration
spring.datasource.url=jdbc:h2:mem:testdb
spring.datasource.driver-class-name=org.h2.Driver
spring.datasource.username=sa
spring.datasource.password=password
spring.h2.console.enabled=true
{{end}}
{{end}}

{{if contains .Dependencies "redis"}}
# Redis configuration
spring.redis.host=localhost
spring.redis.port=6379
spring.redis.timeout=2000ms
{{end}}

{{if contains .Dependencies "mongodb"}}
# MongoDB configuration
spring.data.mongodb.host=localhost
spring.data.mongodb.port=27017
spring.data.mongodb.database={{.ProjectName}}
{{end}}

{{if contains .Dependencies "kafka"}}
# Kafka configuration
spring.kafka.bootstrap-servers=localhost:9092
spring.kafka.consumer.group-id={{.ProjectName}}-group
spring.kafka.consumer.auto-offset-reset=earliest
{{end}}

{{if contains .Dependencies "mail"}}
# Mail configuration
spring.mail.host=smtp.gmail.com
spring.mail.port=587
spring.mail.username=your-email@gmail.com
spring.mail.password=your-password
spring.mail.properties.mail.smtp.auth=true
spring.mail.properties.mail.smtp.starttls.enable=true
{{end}}

# Logging configuration
logging.level.root=INFO
logging.level.{{.PackageName}}=DEBUG
{{if contains .Dependencies "security"}}
logging.level.org.springframework.security=DEBUG
{{end}}`

const ymlTemplate = `# Application configuration
server:
  port: 8080

spring:
  application:
    name: {{.ProjectName}}
{{if contains .Dependencies "data-jpa"}}
  
  # Database configuration
  datasource:
{{if contains .Dependencies "h2"}}
    # H2 Database (in-memory)
    url: jdbc:h2:mem:testdb
    driver-class-name: org.h2.Driver
    username: sa
    password: password
  h2:
    console:
      enabled: true
  jpa:
    database-platform: org.hibernate.dialect.H2Dialect
    hibernate:
      ddl-auto: update
    show-sql: true
{{else if contains .Dependencies "mysql"}}
    # MySQL Database
    url: jdbc:mysql://localhost:3306/{{.ProjectName}}?useSSL=false&serverTimezone=UTC
    username: root
    password: password
    driver-class-name: com.mysql.cj.jdbc.Driver
  jpa:
    hibernate:
      ddl-auto: update
    show-sql: true
    properties:
      hibernate:
        dialect: org.hibernate.dialect.MySQL8Dialect
{{else if contains .Dependencies "postgresql"}}
    # PostgreSQL Database
    url: jdbc:postgresql://localhost:5432/{{.ProjectName}}
    username: postgres
    password: password
    driver-class-name: org.postgresql.Driver
  jpa:
    hibernate:
      ddl-auto: update
    show-sql: true
    properties:
      hibernate:
        dialect: org.hibernate.dialect.PostgreSQLDialect
{{else}}
    # Default H2 configuration
    url: jdbc:h2:mem:testdb
    driver-class-name: org.h2.Driver
    username: sa
    password: password
  h2:
    console:
      enabled: true
{{end}}
{{end}}

{{if contains .Dependencies "redis"}}
  # Redis configuration
  redis:
    host: localhost
    port: 6379
    timeout: 2000ms
{{end}}

{{if contains .Dependencies "mongodb"}}
  # MongoDB configuration
  data:
    mongodb:
      host: localhost
      port: 27017
      database: {{.ProjectName}}
{{end}}

{{if contains .Dependencies "kafka"}}
  # Kafka configuration
  kafka:
    bootstrap-servers: localhost:9092
    consumer:
      group-id: {{.ProjectName}}-group
      auto-offset-reset: earliest
{{end}}

{{if contains .Dependencies "mail"}}
  # Mail configuration
  mail:
    host: smtp.gmail.com
    port: 587
    username: your-email@gmail.com
    password: your-password
    properties:
      mail:
        smtp:
          auth: true
          starttls:
            enable: true
{{end}}

# Logging configuration
logging:
  level:
    root: INFO
    {{.PackageName}}: DEBUG
{{if contains .Dependencies "security"}}
    org.springframework.security: DEBUG
{{end}}`

const gitignoreTemplate = `HELP.md
target/
!.mvn/wrapper/maven-wrapper.jar
!**/src/main/**/target/
!**/src/test/**/target/

### STS ###
.apt_generated
.classpath
.factorypath
.project
.settings
.springBeans
.sts4-cache

### IntelliJ IDEA ###
.idea
*.iws
*.iml
*.ipr

### NetBeans ###
/nbproject/private/
/nbbuild/
/dist/
/nbdist/
/.nb-gradle/
build/
!**/src/main/**/build/
!**/src/test/**/build/

### VS Code ###
.vscode/

### Mac ###
.DS_Store

### Logs ###
*.log
logs/

### Runtime ###
*.pid
*.seed
*.pid.lock

### Coverage ###
coverage/
*.lcov

### Temporary ###
*.tmp
*.temp`

const readmeTemplate = `# {{.ProjectName}}

{{.Description}}

## Getting Started

These instructions will get you a copy of the project up and running on your local machine for development and testing purposes.

### Prerequisites

- Java {{.JavaVersion}} or higher
- {{if eq .Type "maven"}}Maven 3.6+{{else}}Gradle 7.0+{{end}}
{{if contains .Dependencies "mysql"}}
- MySQL 8.0+
{{end}}
{{if contains .Dependencies "postgresql"}}
- PostgreSQL 13+
{{end}}
{{if contains .Dependencies "redis"}}
- Redis 6.0+
{{end}}
{{if contains .Dependencies "mongodb"}}
- MongoDB 4.4+
{{end}}
{{if contains .Dependencies "kafka"}}
- Apache Kafka 2.8+
{{end}}

### Installing

1. Clone the repository
   ` + "```bash" + `
   git clone <repository-url>
   cd {{.ProjectName}}
   ` + "```" + `

2. {{if contains .Dependencies "data-jpa"}}Configure your database connection in ` + "`application.properties`" + ` or ` + "`application.yml`" + `{{end}}

3. Build the project
   ` + "```bash" + `
   {{if eq .Type "maven"}}./mvnw clean install{{else}}./gradlew build{{end}}
   ` + "```" + `

4. Run the application
   ` + "```bash" + `
   {{if eq .Type "maven"}}./mvnw spring-boot:run{{else}}./gradlew bootRun{{end}}
   ` + "```" + `

The application will be available at ` + "`http://localhost:8080`" + `

### Dependencies

This project includes the following Spring Boot starters:

{{range .Dependencies}}
- {{.}}
{{end}}

### API Endpoints

{{if contains .Dependencies "web"}}
The application exposes RESTful APIs. Here are some example endpoints:

- ` + "`GET /api/health`" + ` - Health check endpoint
{{if contains .Dependencies "actuator"}}
- ` + "`GET /actuator`" + ` - Actuator endpoints for monitoring
- ` + "`GET /actuator/health`" + ` - Application health
- ` + "`GET /actuator/info`" + ` - Application info
- ` + "`GET /actuator/metrics`" + ` - Application metrics
{{end}}
{{end}}

### Configuration

{{if contains .Dependencies "data-jpa"}}
#### Database Configuration

{{if contains .Dependencies "h2"}}
The application uses H2 in-memory database by default. You can access the H2 console at ` + "`http://localhost:8080/h2-console`" + `
{{else if contains .Dependencies "mysql"}}
Configure MySQL connection in ` + "`application.properties`" + `:
` + "```properties" + `
spring.datasource.url=jdbc:mysql://localhost:3306/{{.ProjectName}}
spring.datasource.username=your_username
spring.datasource.password=your_password
` + "```" + `
{{else if contains .Dependencies "postgresql"}}
Configure PostgreSQL connection in ` + "`application.properties`" + `:
` + "```properties" + `
spring.datasource.url=jdbc:postgresql://localhost:5432/{{.ProjectName}}
spring.datasource.username=your_username
spring.datasource.password=your_password
` + "```" + `
{{end}}
{{end}}

{{if contains .Dependencies "security"}}
#### Security Configuration

Spring Security is enabled by default. Default credentials:
- Username: ` + "`user`" + `
- Password: Check console logs for generated password
{{end}}

### Testing

Run tests using:
` + "```bash" + `
{{if eq .Type "maven"}}./mvnw test{{else}}./gradlew test{{end}}
` + "```" + `

### Built With

- [Spring Boot](https://spring.io/projects/spring-boot) - {{.SpringBootVersion}}
- [Java](https://openjdk.org/) - {{.JavaVersion}}
- {{if eq .Type "maven"}}[Maven](https://maven.apache.org/) - Dependency Management{{else}}[Gradle](https://gradle.org/) - Build Tool{{end}}

### Contributing

1. Fork the project
2. Create your feature branch (` + "`git checkout -b feature/AmazingFeature`" + `)
3. Commit your changes (` + "`git commit -m 'Add some AmazingFeature'`" + `)
4. Push to the branch (` + "`git push origin feature/AmazingFeature`" + `)
5. Open a Pull Request

### License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.`
