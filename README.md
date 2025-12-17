# Go Gin Clean Architecture Boilerplate

Go/Gin 기반 클린 아키텍처 보일러플레이트입니다.
**NestJS 개발자를 위한 Go 학습 가이드**를 포함합니다.

---

## 📋 목차

1. [프로젝트 평가](#-프로젝트-평가)
2. [NestJS vs Go 비교](#-nestjs-vs-go-비교)
3. [Go 기초 문법](#-go-기초-문법)
4. [프로젝트 구조](#-프로젝트-구조)
5. [레이어별 상세 설명](#-레이어별-상세-설명)
6. [핵심 패턴 이해](#-핵심-패턴-이해)
7. [빠른 시작](#-빠른-시작)
8. [API 엔드포인트](#-api-엔드포인트)
9. [확장 가이드](#-확장-가이드)
10. [모범 사례](#-모범-사례)

---

## 📊 프로젝트 평가

### 종합 점수: ⭐⭐⭐⭐ (4/5)

### ✅ 장점

| 항목 | 설명 |
|------|------|
| **클린 아키텍처** | 레이어 분리가 명확하고 의존성 방향이 올바름 |
| **DIP 준수** | 인터페이스를 통한 의존성 역전 원칙 적용 |
| **설정 관리** | Viper를 활용한 환경별 설정 (YAML + 환경변수) |
| **로깅 시스템** | Zap 로거로 구조화된 로깅 구현 |
| **Graceful Shutdown** | 안전한 서버 종료 처리 |
| **Swagger 문서화** | API 자동 문서화 설정 완료 |
| **CORS/미들웨어** | 프로덕션 수준의 미들웨어 구성 |
| **에러 처리** | 일관된 커스텀 에러 타입 시스템 |
| **동시성 안전** | sync.RWMutex로 메모리 저장소 보호 |

### ⚠️ 개선 가능 영역

| 항목 | 현재 상태 | 권장 사항 |
|------|-----------|-----------|
| **테스트** | 테스트 파일 없음 | 단위/통합 테스트 추가 필요 |
| **DB 구현체** | 메모리만 존재 | PostgreSQL 구현체 추가 |
| **인증** | 미구현 | JWT 미들웨어 추가 |
| **페이지네이션** | 없음 | 목록 조회에 페이지네이션 추가 |
| **트랜잭션** | 없음 | 복잡한 작업용 트랜잭션 패턴 |

### 아키텍처 성숙도

```
[■■■■■■■■□□] 80%
├── 레이어 분리: ████████████ 완벽
├── 의존성 주입: ████████████ 완벽
├── 에러 처리:  ████████░░░░ 양호
├── 테스트:     ░░░░░░░░░░░░ 미구현
└── 보안:       ████░░░░░░░░ 기본
```

---

## 🔄 NestJS vs Go 비교

### 개념 매핑

```mermaid
graph LR
    subgraph NestJS
        NC[Controller]
        NS[Service]
        NR[Repository]
        NE[Entity]
        ND[DTO]
        NM[Module]
    end

    subgraph Go/Gin
        GH[Handler]
        GU[UseCase]
        GR[Repository Interface]
        GE[Entity]
        GD[DTO]
        GM[main.go DI]
    end

    NC -->|"동일"| GH
    NS -->|"동일"| GU
    NR -->|"동일"| GR
    NE -->|"동일"| GE
    ND -->|"동일"| GD
    NM -->|"수동 와이어링"| GM

    style NC fill:#e74c3c
    style NS fill:#3498db
    style NR fill:#27ae60
    style GH fill:#e74c3c
    style GU fill:#3498db
    style GR fill:#27ae60
```

### 상세 비교표

| 개념 | NestJS | Go (이 프로젝트) |
|------|--------|-----------------|
| **프레임워크** | NestJS (Express/Fastify) | Gin |
| **언어** | TypeScript | Go |
| **의존성 주입** | `@Injectable()` 데코레이터 | 생성자 함수 + main.go 수동 와이어링 |
| **모듈 시스템** | `@Module()` 데코레이터 | 패키지 (폴더) 기반 |
| **라우팅** | `@Controller()`, `@Get()` 등 | `router.GET()`, `router.POST()` |
| **미들웨어** | `@UseGuards()`, `@UseInterceptors()` | `router.Use()` |
| **DTO 검증** | `class-validator` 데코레이터 | `binding` 태그 |
| **ORM** | TypeORM, Prisma | GORM, sqlx |
| **설정** | `@nestjs/config` | Viper |
| **로깅** | `@nestjs/common` Logger | Zap |

### 코드 비교 예시

#### 컨트롤러/핸들러

**NestJS:**
```typescript
@Controller('users')
export class UsersController {
  constructor(private readonly usersService: UsersService) {}

  @Post()
  create(@Body() createUserDto: CreateUserDto) {
    return this.usersService.create(createUserDto);
  }

  @Get(':id')
  findOne(@Param('id') id: string) {
    return this.usersService.findOne(id);
  }
}
```

**Go (이 프로젝트):**
```go
type UserHandler struct {
    userUseCase usecase.UserUseCase // 인터페이스에 의존
}

func NewUserHandler(userUseCase usecase.UserUseCase) *UserHandler {
    return &UserHandler{userUseCase: userUseCase}
}

func (h *UserHandler) Create(c *gin.Context) {
    var req dto.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        respondError(c, errors.NewValidation(err.Error()))
        return
    }
    user, err := h.userUseCase.CreateUser(c.Request.Context(), req)
    // ...
}
```

#### 서비스/유스케이스

**NestJS:**
```typescript
@Injectable()
export class UsersService {
  constructor(
    @InjectRepository(User)
    private usersRepository: Repository<User>,
  ) {}

  async create(createUserDto: CreateUserDto): Promise<User> {
    const user = this.usersRepository.create(createUserDto);
    return this.usersRepository.save(user);
  }
}
```

**Go (이 프로젝트):**
```go
type userUseCase struct {
    userRepo repository.UserRepository // 인터페이스에 의존 (DIP)
}

func NewUserUseCase(userRepo repository.UserRepository) UserUseCase {
    return &userUseCase{userRepo: userRepo}
}

func (uc *userUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
    user := entity.NewUser(id, req.Email, req.Name)
    if err := uc.userRepo.Create(ctx, user); err != nil {
        return nil, errors.NewInternal("failed to create user")
    }
    return dto.ToUserResponse(user), nil
}
```

#### 의존성 주입

**NestJS (자동):**
```typescript
@Module({
  imports: [TypeOrmModule.forFeature([User])],
  controllers: [UsersController],
  providers: [UsersService],
})
export class UsersModule {}
```

**Go (수동 - main.go):**
```go
func main() {
    // Infrastructure Layer
    userRepo := memory.NewUserRepository()

    // Application Layer
    userUseCase := usecase.NewUserUseCase(userRepo)

    // Interface Layer
    userHandler := handler.NewUserHandler(userUseCase)

    // 라우터에 등록
    userHandler.RegisterRoutes(v1)
}
```

---

## 📚 Go 기초 문법

### 1. 패키지와 임포트

```go
// 파일의 첫 줄은 반드시 패키지 선언
package main  // 실행 가능한 프로그램
package usecase  // 라이브러리 패키지

// 임포트
import (
    "fmt"                           // 표준 라이브러리
    "go-boilerplate/internal/domain/entity"  // 프로젝트 내부 패키지
    "github.com/gin-gonic/gin"      // 외부 패키지
)
```

**NestJS 비교:**
```typescript
// TypeScript
import { Injectable } from '@nestjs/common';
import { User } from './entity/user.entity';
```

### 2. 변수와 타입

```go
// 변수 선언
var name string = "홍길동"     // 명시적 타입
name := "홍길동"              // 타입 추론 (함수 내에서만)
const MaxUsers = 100         // 상수

// 기본 타입
var (
    isActive bool    = true
    count    int     = 42
    price    float64 = 19.99
    message  string  = "Hello"
)

// 슬라이스 (동적 배열) - TypeScript의 Array와 유사
users := []string{"Alice", "Bob"}
users = append(users, "Charlie")

// 맵 (객체/딕셔너리)
userMap := map[string]int{
    "Alice": 25,
    "Bob":   30,
}
```

**NestJS 비교:**
```typescript
// TypeScript
const name: string = "홍길동";
let isActive: boolean = true;
const users: string[] = ["Alice", "Bob"];
const userMap: Record<string, number> = { Alice: 25, Bob: 30 };
```

### 3. 구조체 (Struct) - 클래스 대체

```go
// 구조체 정의 (TypeScript의 class/interface 대체)
type User struct {
    ID        string    `json:"id"`        // JSON 태그
    Email     string    `json:"email"`
    Name      string    `json:"name"`
    CreatedAt time.Time `json:"created_at"`
}

// 구조체 생성
user := User{
    ID:    "123",
    Email: "test@example.com",
    Name:  "홍길동",
}

// 팩토리 함수 (생성자 대체)
func NewUser(id, email, name string) *User {
    return &User{
        ID:        id,
        Email:     email,
        Name:      name,
        CreatedAt: time.Now(),
    }
}
```

**NestJS 비교:**
```typescript
// TypeScript class
class User {
    constructor(
        public id: string,
        public email: string,
        public name: string,
        public createdAt: Date = new Date(),
    ) {}
}
```

### 4. 메서드

```go
// 구조체에 메서드 연결 (리시버 함수)
// (u *User)가 리시버 - this/self와 유사
func (u *User) UpdateName(name string) {
    u.Name = name
    u.UpdatedAt = time.Now()
}

func (u *User) IsAdmin() bool {
    return u.Role == RoleAdmin
}

// 사용
user := NewUser("1", "test@test.com", "홍길동")
user.UpdateName("김철수")
if user.IsAdmin() {
    // ...
}
```

**NestJS 비교:**
```typescript
class User {
    updateName(name: string): void {
        this.name = name;
        this.updatedAt = new Date();
    }

    isAdmin(): boolean {
        return this.role === Role.ADMIN;
    }
}
```

### 5. 인터페이스

Go의 인터페이스는 **암시적**으로 구현됩니다 (implements 키워드 없음).

```go
// 인터페이스 정의
type UserRepository interface {
    Create(ctx context.Context, user *entity.User) error
    FindByID(ctx context.Context, id entity.UserID) (*entity.User, error)
    FindAll(ctx context.Context) ([]*entity.User, error)
}

// 구현체 - interface를 명시하지 않아도 됨!
type memoryUserRepository struct {
    users map[entity.UserID]*entity.User
}

// 인터페이스의 모든 메서드를 구현하면 자동으로 해당 인터페이스 타입으로 사용 가능
func (r *memoryUserRepository) Create(ctx context.Context, user *entity.User) error {
    r.users[user.ID] = user
    return nil
}

func (r *memoryUserRepository) FindByID(ctx context.Context, id entity.UserID) (*entity.User, error) {
    // ...
}

func (r *memoryUserRepository) FindAll(ctx context.Context) ([]*entity.User, error) {
    // ...
}

// 사용 - 인터페이스 타입으로 반환
func NewUserRepository() UserRepository {
    return &memoryUserRepository{
        users: make(map[entity.UserID]*entity.User),
    }
}
```

**NestJS 비교:**
```typescript
// TypeScript - 명시적 implements 필요
interface UserRepository {
    create(user: User): Promise<User>;
    findById(id: string): Promise<User | null>;
}

class MemoryUserRepository implements UserRepository {
    async create(user: User): Promise<User> { /* ... */ }
    async findById(id: string): Promise<User | null> { /* ... */ }
}
```

### 6. 에러 처리

Go는 예외(Exception) 대신 **다중 반환값**을 사용합니다.

```go
// 함수는 (결과, 에러) 튜플을 반환
func (uc *userUseCase) GetUser(ctx context.Context, id string) (*dto.UserResponse, error) {
    user, err := uc.userRepo.FindByID(ctx, entity.UserID(id))
    if err != nil {  // 에러 체크 필수!
        return nil, err
    }
    return dto.ToUserResponse(user), nil
}

// 호출 측
user, err := userUseCase.GetUser(ctx, "123")
if err != nil {
    // 에러 처리
    log.Printf("사용자 조회 실패: %v", err)
    return
}
// user 사용
```

**NestJS 비교:**
```typescript
// TypeScript - try/catch 사용
async getUser(id: string): Promise<UserResponse> {
    try {
        const user = await this.userRepository.findById(id);
        if (!user) throw new NotFoundException();
        return this.toUserResponse(user);
    } catch (error) {
        throw error;
    }
}
```

### 7. 포인터

```go
// 값 타입 vs 포인터 타입
user := User{Name: "홍길동"}    // 값 (복사됨)
userPtr := &User{Name: "홍길동"} // 포인터 (참조)

// 함수 파라미터
func UpdateUser(user User) {     // 값 전달 (복사본 수정)
    user.Name = "김철수"          // 원본에 영향 없음
}

func UpdateUserPtr(user *User) { // 포인터 전달 (원본 수정)
    user.Name = "김철수"          // 원본 수정됨
}

// 사용
user := User{Name: "홍길동"}
UpdateUser(user)      // user.Name은 여전히 "홍길동"
UpdateUserPtr(&user)  // user.Name은 "김철수"로 변경
```

> **팁:** 구조체가 크거나 수정이 필요하면 포인터(`*Type`)를 사용하세요.

### 8. 고루틴과 채널 (동시성)

```go
// 고루틴 - 경량 스레드 (Node.js의 비동기와 다름!)
go func() {
    // 병렬로 실행
    fmt.Println("Hello from goroutine")
}()

// 채널 - 고루틴 간 통신
ch := make(chan string)

go func() {
    ch <- "결과 전송"  // 채널에 전송
}()

result := <-ch  // 채널에서 수신 (블로킹)

// Context - 취소/타임아웃 전파
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

// ctx를 함수에 전달하여 취소 가능하게 함
user, err := repo.FindByID(ctx, id)
```

---

## 📁 프로젝트 구조

```
go-boilerplate/
├── cmd/
│   └── api/
│       └── main.go                 # 엔트리포인트 & DI 와이어링
├── internal/
│   ├── domain/                     # 🔴 도메인 레이어 (핵심 비즈니스)
│   │   ├── entity/                 # 도메인 엔티티
│   │   │   └── user.go
│   │   └── repository/             # 레포지토리 인터페이스 (추상화)
│   │       └── user_repository.go
│   ├── application/                # 🔵 애플리케이션 레이어 (유스케이스)
│   │   ├── dto/                    # Data Transfer Objects
│   │   │   └── user_dto.go
│   │   └── usecase/                # 비즈니스 로직
│   │       └── user_usecase.go
│   ├── infrastructure/             # 🟢 인프라 레이어 (구현체)
│   │   └── persistence/
│   │       └── memory/             # 메모리 저장소 구현
│   │           └── user_repository.go
│   └── interfaces/                 # 🟡 인터페이스 레이어
│       └── http/
│           └── handler/            # HTTP 핸들러
│               └── user_handler.go
├── pkg/                            # 📦 공유 패키지
│   ├── errors/                     # 공통 에러 처리
│   ├── logger/                     # 로깅 유틸리티
│   └── middleware/                 # HTTP 미들웨어
├── config/
│   ├── config.go                   # 설정 구조체 & 로더
│   └── config.yaml                 # 설정 파일
├── docs/                           # Swagger 문서
├── deployments/                    # 배포 설정 (Docker 등)
├── go.mod                          # Go 모듈 정의
├── go.sum                          # 의존성 체크섬
├── Makefile                        # 빌드 스크립트
└── docker-compose.yaml             # 로컬 인프라
```

### 의존성 흐름도

```mermaid
graph TB
    subgraph "External"
        HTTP[HTTP Client]
        DB[(Database)]
    end

    subgraph "interfaces (인터페이스 레이어)"
        H[Handler<br/>user_handler.go]
        MW[Middleware<br/>logger, cors, recovery]
    end

    subgraph "application (애플리케이션 레이어)"
        UC[UseCase<br/>user_usecase.go]
        DTO[DTO<br/>user_dto.go]
    end

    subgraph "domain (도메인 레이어)"
        E[Entity<br/>user.go]
        RI[Repository Interface<br/>user_repository.go]
    end

    subgraph "infrastructure (인프라 레이어)"
        R[Repository Impl<br/>memory/user_repository.go]
    end

    HTTP --> MW --> H
    H --> UC
    UC --> DTO
    UC --> RI
    R -.->|implements| RI
    R --> E
    UC --> E
    R --> DB

    style E fill:#ff6b6b,color:#fff
    style RI fill:#ff6b6b,color:#fff
    style UC fill:#4ecdc4,color:#fff
    style DTO fill:#4ecdc4,color:#fff
    style H fill:#ffe66d,color:#333
    style R fill:#95e1d3,color:#333
```

### 의존성 방향 (화살표 = "의존한다")

```mermaid
graph LR
    I[Interfaces] --> A[Application]
    A --> D[Domain]
    Inf[Infrastructure] --> D

    style D fill:#ff6b6b,color:#fff
    style A fill:#4ecdc4,color:#fff
    style I fill:#ffe66d,color:#333
    style Inf fill:#95e1d3,color:#333
```

**핵심 규칙:**
- `Domain`은 어떤 레이어에도 의존하지 않음 (가장 안정적)
- `Application`은 `Domain`에만 의존
- `Infrastructure`는 `Domain` 인터페이스를 구현
- `Interfaces`는 `Application`에 의존

---

## 📖 레이어별 상세 설명

### 1. Domain 레이어 (internal/domain/)

**역할:** 핵심 비즈니스 규칙과 엔티티 정의

#### entity/user.go

```go
package entity

// UserID 커스텀 타입 (타입 안전성)
type UserID string

// UserRole 열거형 대체
type UserRole string

const (
    RoleAdmin  UserRole = "admin"
    RoleMember UserRole = "member"
)

// User 도메인 엔티티 - 비즈니스 규칙 포함
type User struct {
    ID        UserID
    Email     string
    Name      string
    Role      UserRole
    Active    bool
    CreatedAt time.Time
    UpdatedAt time.Time
}

// NewUser 팩토리 함수 - 비즈니스 규칙 적용
func NewUser(id UserID, email, name string) *User {
    now := time.Now()
    return &User{
        ID:        id,
        Email:     email,
        Name:      name,
        Role:      RoleMember,  // 기본값: 일반 회원
        Active:    true,        // 기본값: 활성화
        CreatedAt: now,
        UpdatedAt: now,
    }
}

// 도메인 메서드들 - 비즈니스 로직 캡슐화
func (u *User) Deactivate() error {
    u.Active = false
    u.UpdatedAt = time.Now()
    return nil
}

func (u *User) PromoteToAdmin() {
    u.Role = RoleAdmin
    u.UpdatedAt = time.Now()
}

func (u *User) IsAdmin() bool {
    return u.Role == RoleAdmin
}
```

**NestJS 비교:**
```typescript
// NestJS Entity
@Entity()
export class User {
    @PrimaryColumn()
    id: string;

    @Column()
    email: string;

    @Column({ default: 'member' })
    role: UserRole;

    // 비즈니스 메서드
    promoteToAdmin(): void {
        this.role = UserRole.ADMIN;
    }
}
```

#### repository/user_repository.go

```go
package repository

// UserRepository 인터페이스 - 저장소 추상화
// Infrastructure 레이어에서 구현
type UserRepository interface {
    Create(ctx context.Context, user *entity.User) error
    FindByID(ctx context.Context, id entity.UserID) (*entity.User, error)
    FindByEmail(ctx context.Context, email string) (*entity.User, error)
    FindAll(ctx context.Context) ([]*entity.User, error)
    Update(ctx context.Context, user *entity.User) error
    Delete(ctx context.Context, id entity.UserID) error
}
```

**왜 Domain에 인터페이스가 있나요?**

```mermaid
graph LR
    subgraph "잘못된 설계"
        UC1[UseCase] --> Repo1[Repository 구현체]
    end

    subgraph "올바른 설계 (DIP)"
        UC2[UseCase] --> RI[Repository Interface]
        Repo2[Repository 구현체] -.->|implements| RI
    end
```

- UseCase가 구현체에 직접 의존하면 결합도가 높아짐
- 인터페이스를 Domain에 두면 UseCase는 추상화에만 의존
- 구현체(Memory, PostgreSQL)를 자유롭게 교체 가능

---

### 2. Application 레이어 (internal/application/)

**역할:** 유스케이스(비즈니스 로직) 조율, DTO 정의

#### dto/user_dto.go

```go
package dto

// ===== Request DTOs =====

// CreateUserRequest 사용자 생성 요청
type CreateUserRequest struct {
    Email string `json:"email" binding:"required,email"`      // 검증: 필수, 이메일 형식
    Name  string `json:"name" binding:"required,min=2,max=100"` // 검증: 필수, 2-100자
}

// UpdateUserRequest 사용자 수정 요청
type UpdateUserRequest struct {
    Name string `json:"name" binding:"required,min=2,max=100"`
}

// ===== Response DTOs =====

// UserResponse 사용자 응답 - 노출할 필드만 포함
type UserResponse struct {
    ID        string `json:"id"`
    Email     string `json:"email"`
    Name      string `json:"name"`
    Role      string `json:"role"`
    Active    bool   `json:"active"`
    CreatedAt string `json:"created_at"`
    UpdatedAt string `json:"updated_at"`
}

// ===== 변환 함수 =====

// ToUserResponse Entity -> DTO 변환
func ToUserResponse(user *entity.User) *UserResponse {
    return &UserResponse{
        ID:        string(user.ID),
        Email:     user.Email,
        Name:      user.Name,
        Role:      string(user.Role),
        Active:    user.Active,
        CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z"),
        UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z"),
    }
}
```

**NestJS 비교:**
```typescript
// NestJS DTO
export class CreateUserDto {
    @IsEmail()
    @IsNotEmpty()
    email: string;

    @IsString()
    @MinLength(2)
    @MaxLength(100)
    name: string;
}
```

#### usecase/user_usecase.go

```go
package usecase

// UserUseCase 인터페이스 - 유스케이스 추상화
type UserUseCase interface {
    CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error)
    GetUser(ctx context.Context, id string) (*dto.UserResponse, error)
    GetAllUsers(ctx context.Context) (*dto.ListUsersResponse, error)
    UpdateUser(ctx context.Context, id string, req dto.UpdateUserRequest) (*dto.UserResponse, error)
    DeleteUser(ctx context.Context, id string) error
}

// userUseCase 구현체 (소문자 = private)
type userUseCase struct {
    userRepo repository.UserRepository // 인터페이스에 의존 (DIP)
}

// NewUserUseCase 생성자 - 의존성 주입
func NewUserUseCase(userRepo repository.UserRepository) UserUseCase {
    return &userUseCase{
        userRepo: userRepo,
    }
}

// CreateUser 사용자 생성 유스케이스
func (uc *userUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*dto.UserResponse, error) {
    // 1. 비즈니스 규칙: 이메일 중복 체크
    existing, err := uc.userRepo.FindByEmail(ctx, req.Email)
    if err != nil && !errors.IsNotFound(err) {
        return nil, errors.NewInternal("failed to check existing user")
    }
    if existing != nil {
        return nil, errors.NewConflict("email already exists")
    }

    // 2. 새 ID 생성
    id := entity.UserID(uuid.New().String())

    // 3. 도메인 엔티티 생성 (비즈니스 규칙 적용)
    user := entity.NewUser(id, req.Email, req.Name)

    // 4. 저장
    if err := uc.userRepo.Create(ctx, user); err != nil {
        return nil, errors.NewInternal("failed to create user")
    }

    // 5. DTO 변환 후 반환
    return dto.ToUserResponse(user), nil
}
```

**유스케이스 흐름:**

```mermaid
sequenceDiagram
    participant H as Handler
    participant UC as UseCase
    participant R as Repository
    participant E as Entity

    H->>UC: CreateUser(DTO)
    UC->>R: FindByEmail() (중복 체크)
    R-->>UC: nil (없음)
    UC->>E: NewUser() (엔티티 생성)
    E-->>UC: *User
    UC->>R: Create(user)
    R-->>UC: nil (성공)
    UC-->>H: UserResponse DTO
```

---

### 3. Infrastructure 레이어 (internal/infrastructure/)

**역할:** Domain 인터페이스의 실제 구현 (DB, 외부 API 등)

#### persistence/memory/user_repository.go

```go
package memory

// userRepository 메모리 기반 구현체
type userRepository struct {
    mu    sync.RWMutex                      // 동시성 보호
    users map[entity.UserID]*entity.User   // 메모리 저장소
}

// NewUserRepository 생성자 - 인터페이스 타입 반환
func NewUserRepository() repository.UserRepository {
    return &userRepository{
        users: make(map[entity.UserID]*entity.User),
    }
}

// Create 구현
func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
    r.mu.Lock()         // 쓰기 락
    defer r.mu.Unlock() // 함수 종료 시 자동 해제

    // 복사본 저장 (외부 변경 방지)
    userCopy := *user
    r.users[user.ID] = &userCopy
    return nil
}

// FindByID 구현
func (r *userRepository) FindByID(ctx context.Context, id entity.UserID) (*entity.User, error) {
    r.mu.RLock()         // 읽기 락 (여러 고루틴 동시 읽기 가능)
    defer r.mu.RUnlock()

    user, exists := r.users[id]
    if !exists {
        return nil, errors.NewNotFound("user", string(id))
    }

    // 복사본 반환
    userCopy := *user
    return &userCopy, nil
}
```

**왜 복사본을 저장/반환하나요?**

```go
// 문제: 원본 참조 반환 시
user, _ := repo.FindByID(ctx, "1")
user.Name = "해킹!" // 저장소 내부 데이터가 변경됨!

// 해결: 복사본 반환
userCopy := *user
return &userCopy, nil // 원본은 안전
```

---

### 4. Interfaces 레이어 (internal/interfaces/)

**역할:** 외부와의 통신 (HTTP, gRPC, CLI 등)

#### http/handler/user_handler.go

```go
package handler

// UserHandler HTTP 핸들러
type UserHandler struct {
    userUseCase usecase.UserUseCase // 인터페이스에 의존
}

// NewUserHandler 생성자
func NewUserHandler(userUseCase usecase.UserUseCase) *UserHandler {
    return &UserHandler{userUseCase: userUseCase}
}

// RegisterRoutes 라우트 등록
func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup) {
    users := rg.Group("/users")
    {
        users.POST("", h.Create)
        users.GET("", h.GetAll)
        users.GET("/:id", h.GetByID)
        users.PUT("/:id", h.Update)
        users.DELETE("/:id", h.Delete)
    }
}

// Create 사용자 생성 핸들러
// @Summary 사용자 생성
// @Tags users
// @Accept json
// @Produce json
// @Param request body dto.CreateUserRequest true "사용자 생성 요청"
// @Success 201 {object} dto.UserResponse
// @Router /api/v1/users [post]
func (h *UserHandler) Create(c *gin.Context) {
    // 1. 요청 바인딩 & 검증
    var req dto.CreateUserRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        respondError(c, errors.NewValidation(err.Error()))
        return
    }

    // 2. 유스케이스 호출
    user, err := h.userUseCase.CreateUser(c.Request.Context(), req)
    if err != nil {
        respondError(c, err)
        return
    }

    // 3. 응답
    c.JSON(http.StatusCreated, gin.H{
        "success": true,
        "data":    user,
    })
}

// respondError 통일된 에러 응답
func respondError(c *gin.Context, err error) {
    status := http.StatusInternalServerError

    switch {
    case errors.IsNotFound(err):
        status = http.StatusNotFound
    case errors.IsValidation(err):
        status = http.StatusBadRequest
    case errors.IsConflict(err):
        status = http.StatusConflict
    }

    c.JSON(status, gin.H{
        "success": false,
        "error":   err.Error(),
    })
}
```

---

## 🔑 핵심 패턴 이해

### 1. 의존성 주입 (Dependency Injection)

```mermaid
graph TB
    subgraph "main.go에서 조립"
        M[main.go]
    end

    subgraph "생성 순서"
        R[1. Repository 생성]
        UC[2. UseCase 생성<br/>Repository 주입]
        H[3. Handler 생성<br/>UseCase 주입]
    end

    M --> R --> UC --> H
```

**main.go:**
```go
func main() {
    // 의존성 조립 (바텀업)
    userRepo := memory.NewUserRepository()     // 구현체 생성
    userUseCase := usecase.NewUserUseCase(userRepo)  // 인터페이스로 주입
    userHandler := handler.NewUserHandler(userUseCase)

    // 라우터 등록
    userHandler.RegisterRoutes(v1)
}
```

**NestJS와의 차이:**
- NestJS: `@Injectable()` + IoC 컨테이너가 자동 주입
- Go: main.go에서 수동으로 조립 (더 명시적이고 제어 가능)

### 2. 인터페이스 기반 설계 (DIP)

```go
// 고수준 모듈 (UseCase)
type userUseCase struct {
    userRepo repository.UserRepository  // 인터페이스에 의존
}

// 저수준 모듈 (Memory Repository)
type memoryUserRepository struct { /* ... */ }

// 저수준 모듈 (PostgreSQL Repository) - 나중에 추가
type postgresUserRepository struct { /* ... */ }

// main.go에서 구현체 교체만으로 전환 가능
userRepo := memory.NewUserRepository()      // 개발용
// userRepo := postgres.NewUserRepository(db) // 운영용
userUseCase := usecase.NewUserUseCase(userRepo)
```

### 3. 에러 처리 패턴

```go
// pkg/errors/errors.go - 커스텀 에러 타입
type AppError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

// 에러 생성 함수
func NewNotFound(resource, id string) *AppError {
    return &AppError{
        Code:    "NOT_FOUND",
        Message: fmt.Sprintf("%s with id '%s' not found", resource, id),
    }
}

// 에러 타입 체크 함수
func IsNotFound(err error) bool {
    if e, ok := err.(*AppError); ok {
        return e.Code == "NOT_FOUND"
    }
    return false
}

// Handler에서 사용
func respondError(c *gin.Context, err error) {
    switch {
    case errors.IsNotFound(err):
        c.JSON(404, gin.H{"error": err.Error()})
    case errors.IsValidation(err):
        c.JSON(400, gin.H{"error": err.Error()})
    default:
        c.JSON(500, gin.H{"error": "internal error"})
    }
}
```

---

## 🚀 빠른 시작

### 필수 요구사항

- Go 1.21 이상
- Make (선택)

### 설치 및 실행

```bash
# 1. 저장소 클론
git clone <repository-url>
cd go-boilerplate

# 2. 의존성 설치
go mod download

# 3. 개발 도구 설치 (선택)
make install-tools

# 4. 실행
make dev
# 또는
go run cmd/api/main.go

# 5. Swagger UI 접속
open http://localhost:38080/swagger/index.html
```

### 환경 설정

```bash
# .env 파일 생성 (선택)
cp .env.example .env

# 또는 환경변수로 설정
export APP_SERVER_PORT=8080
export APP_SERVER_ENVIRONMENT=production
export APP_LOGGING_LEVEL=info
```

### Docker로 실행

```bash
# 로컬 인프라 (PostgreSQL, Redis) 실행
make docker-up

# Docker 이미지 빌드
make docker-build

# 전체 실행
make docker-all
```

---

## 📡 API 엔드포인트

### 사용자 CRUD

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | 헬스 체크 |
| POST | `/api/v1/users` | 사용자 생성 |
| GET | `/api/v1/users` | 모든 사용자 조회 |
| GET | `/api/v1/users/:id` | ID로 사용자 조회 |
| PUT | `/api/v1/users/:id` | 사용자 수정 |
| DELETE | `/api/v1/users/:id` | 사용자 삭제 |

### API 테스트

```bash
# 사용자 생성
curl -X POST http://localhost:38080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email": "test@example.com", "name": "홍길동"}'

# 응답 예시
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "email": "test@example.com",
    "name": "홍길동",
    "role": "member",
    "active": true,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}

# 모든 사용자 조회
curl http://localhost:38080/api/v1/users

# ID로 조회
curl http://localhost:38080/api/v1/users/{id}

# 사용자 수정
curl -X PUT http://localhost:38080/api/v1/users/{id} \
  -H "Content-Type: application/json" \
  -d '{"name": "김철수"}'

# 사용자 삭제
curl -X DELETE http://localhost:38080/api/v1/users/{id}
```

---

## 🔧 확장 가이드

### 1. PostgreSQL 레포지토리 추가

```bash
# 파일 생성
mkdir -p internal/infrastructure/persistence/postgres
touch internal/infrastructure/persistence/postgres/user_repository.go
```

```go
// internal/infrastructure/persistence/postgres/user_repository.go
package postgres

import (
    "context"
    "database/sql"

    "go-boilerplate/internal/domain/entity"
    "go-boilerplate/internal/domain/repository"
)

type userRepository struct {
    db *sql.DB
}

func NewUserRepository(db *sql.DB) repository.UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *entity.User) error {
    query := `INSERT INTO users (id, email, name, role, active, created_at, updated_at)
              VALUES ($1, $2, $3, $4, $5, $6, $7)`
    _, err := r.db.ExecContext(ctx, query,
        user.ID, user.Email, user.Name, user.Role, user.Active, user.CreatedAt, user.UpdatedAt)
    return err
}

// ... 나머지 메서드 구현
```

**main.go 수정:**
```go
// 기존
userRepo := memory.NewUserRepository()

// 변경
db, _ := sql.Open("postgres", cfg.Database.URL)
userRepo := postgres.NewUserRepository(db)
```

### 2. 새 도메인 추가 (예: Product)

```mermaid
graph LR
    A[1. Entity 생성] --> B[2. Repository Interface]
    B --> C[3. DTO 정의]
    C --> D[4. UseCase 구현]
    D --> E[5. Handler 작성]
    E --> F[6. main.go 와이어링]
```

**단계별 파일:**

```go
// 1. internal/domain/entity/product.go
type Product struct {
    ID        ProductID
    Name      string
    Price     float64
    Stock     int
    CreatedAt time.Time
}

// 2. internal/domain/repository/product_repository.go
type ProductRepository interface {
    Create(ctx context.Context, product *Product) error
    FindByID(ctx context.Context, id ProductID) (*Product, error)
    // ...
}

// 3. internal/application/dto/product_dto.go
type CreateProductRequest struct {
    Name  string  `json:"name" binding:"required"`
    Price float64 `json:"price" binding:"required,min=0"`
    Stock int     `json:"stock" binding:"min=0"`
}

// 4. internal/application/usecase/product_usecase.go
type productUseCase struct {
    productRepo repository.ProductRepository
}

// 5. internal/interfaces/http/handler/product_handler.go
type ProductHandler struct {
    productUseCase usecase.ProductUseCase
}

// 6. cmd/api/main.go
productRepo := memory.NewProductRepository()
productUseCase := usecase.NewProductUseCase(productRepo)
productHandler := handler.NewProductHandler(productUseCase)
productHandler.RegisterRoutes(v1)
```

### 3. JWT 인증 미들웨어 추가

```go
// pkg/middleware/auth.go
package middleware

func JWTAuth(secret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.AbortWithStatusJSON(401, gin.H{"error": "missing authorization header"})
            return
        }

        tokenString := strings.TrimPrefix(authHeader, "Bearer ")

        token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
            return []byte(secret), nil
        })

        if err != nil || !token.Valid {
            c.AbortWithStatusJSON(401, gin.H{"error": "invalid token"})
            return
        }

        claims := token.Claims.(jwt.MapClaims)
        c.Set("userID", claims["sub"])
        c.Next()
    }
}

// main.go에서 사용
protected := v1.Group("/")
protected.Use(middleware.JWTAuth(cfg.Auth.JWTSecret))
{
    userHandler.RegisterProtectedRoutes(protected)
}
```

---

## 📋 모범 사례

### 1. 코드 구조

```go
// ✅ 좋은 예: 인터페이스에 의존
type userUseCase struct {
    userRepo repository.UserRepository  // 인터페이스
}

// ❌ 나쁜 예: 구현체에 직접 의존
type userUseCase struct {
    userRepo *memory.UserRepository  // 구현체
}
```

### 2. 에러 처리

```go
// ✅ 좋은 예: 에러 래핑
if err != nil {
    return nil, fmt.Errorf("failed to create user: %w", err)
}

// ❌ 나쁜 예: 에러 무시
user, _ := repo.FindByID(ctx, id)  // 에러 무시!
```

### 3. Context 전파

```go
// ✅ 좋은 예: Context 전달
func (uc *userUseCase) GetUser(ctx context.Context, id string) (*User, error) {
    return uc.repo.FindByID(ctx, id)  // ctx 전달
}

// ❌ 나쁜 예: Context 무시
func (uc *userUseCase) GetUser(id string) (*User, error) {
    return uc.repo.FindByID(context.Background(), id)  // 취소 불가
}
```

### 4. 동시성 안전

```go
// ✅ 좋은 예: Mutex 사용
type cache struct {
    mu    sync.RWMutex
    items map[string]Item
}

func (c *cache) Get(key string) (Item, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    item, ok := c.items[key]
    return item, ok
}

// ❌ 나쁜 예: 동시성 고려 없음
type cache struct {
    items map[string]Item  // 레이스 컨디션 발생!
}
```

### 5. 테스트 작성

```go
// internal/application/usecase/user_usecase_test.go
func TestCreateUser(t *testing.T) {
    // Given
    mockRepo := &MockUserRepository{}
    useCase := NewUserUseCase(mockRepo)

    mockRepo.On("FindByEmail", mock.Anything, "test@test.com").Return(nil, errors.NewNotFound("user", "test@test.com"))
    mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*entity.User")).Return(nil)

    // When
    result, err := useCase.CreateUser(context.Background(), dto.CreateUserRequest{
        Email: "test@test.com",
        Name:  "Test User",
    })

    // Then
    assert.NoError(t, err)
    assert.NotNil(t, result)
    assert.Equal(t, "test@test.com", result.Email)
}
```

---

## 🎯 다음 단계

1. **테스트 추가**: 단위 테스트, 통합 테스트 작성
2. **DB 구현체**: PostgreSQL/MySQL 레포지토리 구현
3. **인증 구현**: JWT 기반 인증/인가
4. **캐싱**: Redis 캐시 레이어 추가
5. **API 버저닝**: v2 API 추가
6. **모니터링**: Prometheus + Grafana 연동

---

## 📚 참고 자료

- [Go 공식 문서](https://go.dev/doc/)
- [Gin 프레임워크](https://gin-gonic.com/docs/)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)

---

## 📝 라이선스

MIT License
