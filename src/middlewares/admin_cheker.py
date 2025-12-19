# admin_middleware.py
from starlette.middleware.base import BaseHTTPMiddleware
from fastapi import Request
from fastapi.responses import JSONResponse
from jose import jwt, JWTError

from src.config import SECRET_KEY
from src.utils.jwt_tokens import ALGORITHM

class AdminRoleMiddleware(BaseHTTPMiddleware):
    async def dispatch(self, request: Request, call_next):
        # Применяем только к /admin путям
        if "/admin" not in request.url.path:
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
            is_admin = payload.get("is_admin")

            if not user_id or is_admin is None:
                return JSONResponse(
                    status_code=401,
                    content={"detail": "Invalid token payload"},
                    headers={"WWW-Authenticate": "Bearer"},
                )

            if not is_admin:
                return JSONResponse(
                    status_code=403,
                    content={"detail": "Admin access required"},
                )

            # при желании:
            request.state.user_id = user_id
            request.state.is_admin = is_admin

            return await call_next(request)

        except JWTError:
            return JSONResponse(
                status_code=401,
                content={"detail": "Invalid or expired token"},
                headers={"WWW-Authenticate": "Bearer"},
            )
        except Exception:
            return JSONResponse(
                status_code=500,
                content={"detail": "Internal server error"},
            )
