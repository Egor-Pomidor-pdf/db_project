# src/middleware/auth_middleware.py
from starlette.middleware.base import BaseHTTPMiddleware
from fastapi import Request
from fastapi.responses import JSONResponse
from jose import jwt, JWTError
from src.config import SECRET_KEY
from src.utils.jwt_tokens import ALGORITHM

class TokenValidationMiddleware(BaseHTTPMiddleware):
    # Маршруты, которые не требуют access-токена
    excluded_paths = {
        "/auth/token",
        "/auth/refresh",
        "/auth/logout",
        "/auth/request-password-reset",
        "/auth/verify-reset-token",
        "/auth/reset-password",
        "/docs",
        "/openapi.json",
        "/favicon.ico",
        "/redoc",
    }

    excluded_paths_prod = {
        "/api/auth/token",
        "/api/auth/refresh",
        "/api/auth/logout",
        "/api/docs",
        "/api/openapi.json",
        "/api/favicon.ico",
        "/api/redoc",
    }

    async def dispatch(self, request: Request, call_next):
        path = request.url.path

        # Пускаем без проверок на публичные
        if path in self.excluded_paths or path.startswith("/static") or path.startswith("/auth/verify-reset-token"):
            return await call_next(request)

        auth_header = request.headers.get("authorization")
        if not auth_header or not auth_header.lower().startswith("bearer "):
            return JSONResponse(
                status_code=401,
                content={"detail": "Not authenticated"},
                headers={"WWW-Authenticate": "Bearer"},
            )

        token = auth_header.split(" ", 1)[1].strip()

        try:
            payload = jwt.decode(token, SECRET_KEY, algorithms=[ALGORITHM])
            user_id = payload.get("sub")
            if not user_id:
                return JSONResponse(
                    status_code=401,
                    content={"detail": "Invalid token payload"},
                    headers={"WWW-Authenticate": "Bearer"},
                )

            request.state.user = {
                "id": user_id,
                "is_admin": payload.get("is_admin", False),
            }

            return await call_next(request)

        except JWTError:
            return JSONResponse(
                status_code=401,
                content={"detail": "Invalid or expired token"},
                headers={"WWW-Authenticate": "Bearer"},
            )
