from datetime import timedelta
from typing import Annotated
from fastapi import APIRouter, HTTPException, Depends, Request, Response
from fastapi.security import OAuth2PasswordRequestForm
from starlette.responses import JSONResponse
from src.api.dependses import UOWDep, get_redis_pool
from src.config import settings
from src.db.async_cache import RedisPool
from src.schemas.other_requests import EmailRequest, VerifyEmailRequest, PasswordRequest, ResetPasswordRequest, \
    NewPasswordRequest
from src.schemas.peoples import EmployerCreate
from src.services.employer_service import EmployerService
from src.utils.jwt_tokens import user_dep, Token, create_tokens, REFRESH_TOKEN_COOKIE_NAME, \
    refresh_tokens
from src.utils.email_manager import EmailManager
from src.utils.password_manager import PasswordManager

router = APIRouter(
    tags=['auth'],
    prefix='/auth',
)


@router.post('/token')
async def login_for_get_token(
        response: Response,
        request: Request,
        form_data: Annotated[OAuth2PasswordRequestForm, Depends()],
        uow: UOWDep
):

    user = await EmployerService().authenticate(uow, form_data.username, form_data.password)
    if not user:
        return {'status': False}

    client_ip = request.client.host
    access_token, refresh_token = create_tokens(
        user_id=str(user.id),
        is_admin=user.is_admin,
        ip=client_ip
    )

    response.set_cookie(
        key=REFRESH_TOKEN_COOKIE_NAME,  # "refresh_token"
        value=refresh_token,
        httponly=True,
        secure=settings.COOKIE_SECURE,  # False локально, True в проде
        samesite=settings.COOKIE_SAMESITE,  # "lax"/"strict"/"none"
        max_age=int(timedelta(days=7).total_seconds()),
        # domain=settings.COOKIE_DOMAIN,       # если нужно
    )

    return {
        "access_token": access_token,  # Теперь возвращаем токен и в теле ответа
        "token_type": "bearer",
        "status": True
    }


@router.post('/refresh', response_model=Token)
async def refresh_token_pair(
        request: Request,
        response: Response
):
    return await refresh_tokens(request, response)


@router.get('/profile')
async def get_profile(user: user_dep, uow: UOWDep):
    user_data = await EmployerService().get_current_employer(uow, int(user.id))
    return {
        "user": user_data,
    }


@router.get('/check_admin')
async def check_admin(user:user_dep):
    if not user.is_admin:
        raise HTTPException(
            status_code=400,
            detail="Admin access denied"
        )
    return JSONResponse(
        status_code=200,
        content={"detail": "Admin access required"},
    )


@router.post("/send-verification-code")
async def send_verification_code(
        request: EmailRequest,  # Принимаем JSON
        uow: UOWDep,
        redis: RedisPool = Depends(get_redis_pool)
):
    email = request.email  # Получаем email из JSON тела

    employer_service = EmployerService()
    is_exist = await employer_service.is_exist_email(uow, email)

    if is_exist:
        raise HTTPException(status_code=409, detail='Email already registered')

    email_manager = EmailManager(email)
    await email_manager.send_code(redis.client())
    return {"message": "Код подтверждения отправлен"}


@router.post("/verify-email")
async def verify_email(
        request: VerifyEmailRequest,  # Принимаем данные как JSON тело
        user: user_dep,
        uow: UOWDep,
        redis: RedisPool = Depends(get_redis_pool)
):
    # Получаем код из Redis
    email_manager = EmailManager(request.email)
    is_success = await email_manager.verify_email_and_code(redis.client(), request.code)

    if not is_success:
        raise HTTPException(
            status_code=400,
            detail="Неверный код подтверждения"
        )

    employer_service = EmployerService()
    await employer_service.edit_email(uow, request.email, int(user.id))

    return {"message": "Email успешно изменен"}


@router.post('/change-password')
async def change_password(
        request: PasswordRequest,
        user: user_dep,
        uow: UOWDep,
):
    employer_service = EmployerService()
    success = await employer_service.edit_password(
        uow,
        request.current_password,
        request.new_password,
        int(user.id)
    )

    if not success:
        raise HTTPException(
            status_code=400,
            detail="Неверный текущий пароль"
        )

    return {"status": "success", "message": "Пароль успешно изменен"}


@router.post('/admin/register')
async def register(new_user: EmployerCreate, uow: UOWDep, user: user_dep):
    id = await EmployerService().add_employer(uow, new_user, int(user.id))
    return {
        'status': 'success',
        'id': id
    }

@router.post('v2/admin/register')
async def register(new_user: EmployerCreate, uow: UOWDep):
    id = await EmployerService().add_creator(uow, new_user)
    return {
        'status': 'success',
        'id': id
    }


@router.post("/logout")
async def logout(response: Response):
    response.delete_cookie('access_token')
    response.delete_cookie('refresh_token')
    return {"message": "Logged out successfully"}


@router.post("/request-password-reset")
async def request_reset_link(
        uow: UOWDep,
        request: Request,
        data: ResetPasswordRequest,
        redis: RedisPool = Depends(get_redis_pool),
):
    is_valid = await EmployerService().validate_email(data.email, uow)
    if not is_valid:
        raise HTTPException(status_code=404, detail="Email is not registered")

    password_manager = PasswordManager(redis.client())
    await password_manager.save_code_and_send(request, data.email)
    return {'status': 'success'}


@router.get("/verify-reset-token")
async def verify_reset_token(token: str, redis: RedisPool = Depends(get_redis_pool)):
    password_manager = PasswordManager(redis.client())
    return await password_manager.verify_reset_token(token)


@router.post("/reset-password")
async def reset_password(
        uow: UOWDep,
        data: NewPasswordRequest,
        redis: RedisPool = Depends(get_redis_pool),
):
    password_manager = PasswordManager(redis.client())
    email = await password_manager.clear_redis(data.token)

    employer_service = EmployerService()
    await employer_service.edit_password_after_validate(uow, data.new_password, email)
