FROM python:3.11-slim
WORKDIR /app
COPY requirements.txt /app/requirements.txt
RUN pip install --no-cache-dir -r requirements.txt
COPY task_decomposer.py /app/task_decomposer.py
EXPOSE 8081
CMD ["python", "/app/task_decomposer.py"]
