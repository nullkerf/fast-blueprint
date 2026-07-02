import uvicorn

from server import create_app
from server.config import settings

app = create_app()

if __name__ == "__main__":
    uvicorn.run(
        "server.__main__:app",
        host=settings.HOST,
        port=settings.PORT,
        reload=settings.is_development,
    )
