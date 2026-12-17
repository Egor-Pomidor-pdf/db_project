from pydantic import BaseModel, EmailStr, Field


class EmailRequest(BaseModel):
    email: EmailStr


class VerifyEmailRequest(BaseModel):
    email: EmailStr
    code: str


class PasswordRequest(BaseModel):
    current_password: str
    new_password: str = Field(min_length=12, max_length=72)


class ResetPasswordRequest(BaseModel):
    email: EmailStr


class NewPasswordRequest(BaseModel):
    token: str
    new_password: str = Field(min_length=12, max_length=72)


class DeleteRequest(BaseModel):
    id: int
    name_object: str
