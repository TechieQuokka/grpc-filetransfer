# gRPC File Transfer

Go + gRPC를 활용한 파일 업로드/다운로드 프로토타입.

## 기능

| RPC | 스트리밍 방식 | 설명 |
|-----|-------------|------|
| `Upload` | Client streaming | 파일을 1MB 청크로 분할하여 서버에 업로드 |
| `Download` | Server streaming | 서버에서 1MB 청크로 파일 다운로드 |
| `ListFiles` | Unary | 업로드된 파일 목록 조회 (이름, 크기, SHA256, 시간) |

- 전송 중 진행률(%) 실시간 표시
- SHA256 해시를 통한 파일 무결성 검증
- 디렉토리 트래버설 방지 (파일명 검증)

## 프로젝트 구조

```
grpc-filetransfer/
├── proto/transfer/transfer.proto   # 서비스 정의
├── gen/transfer/                   # protoc 생성 코드
├── cmd/
│   ├── server/main.go              # 서버 엔트리포인트
│   └── client/main.go              # CLI 엔트리포인트
├── internal/
│   ├── server/server.go            # gRPC 서비스 구현
│   ├── client/client.go            # 업로드/다운로드/목록 로직
│   └── config/config.go            # 공유 상수
├── uploads/                        # 기본 파일 저장 디렉토리
└── Makefile
```

## 요구사항

- Go 1.24+
- protoc (protobuf compiler)
- protoc-gen-go, protoc-gen-go-grpc 플러그인

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

## 빌드

```bash
make build
```

## 사용법

### 서버 실행

```bash
./bin/server                          # 기본: 포트 50051, 저장 디렉토리 ./uploads
./bin/server -port 8080 -dir /tmp/store
```

### 파일 업로드

```bash
./bin/client upload <파일경로>
```

```
uploading: 100.0% (5242880 / 5242880 bytes)
upload complete: testfile.bin (5242880 bytes, sha256: 1dadf908...)
```

### 파일 다운로드

```bash
./bin/client download <파일명> [저장경로]
```

```
downloading: 100.0% (5242880 / 5242880 bytes)
download complete: testfile.bin -> ./downloaded.bin (5242880 bytes, sha256: 1dadf908...)
```

### 파일 목록

```bash
./bin/client list
```

```
NAME                                   SIZE  SHA256            MODIFIED
----------------------------  ------------  ----------------  -------------------
testfile.bin                        5242880  1dadf908365f3f31  1774418611
```

## Proto 서비스 정의

```protobuf
service FileTransfer {
  rpc Upload(stream UploadRequest) returns (UploadResponse);
  rpc Download(DownloadRequest) returns (stream DownloadResponse);
  rpc ListFiles(ListFilesRequest) returns (ListFilesResponse);
}
```

`Upload`과 `Download`는 `oneof` 패턴을 사용하여 첫 메시지에 메타데이터(파일명, 크기), 이후 메시지에 청크 데이터를 전송한다.
