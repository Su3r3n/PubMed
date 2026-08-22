import psycopg2
from sentence_transformers import SentenceTransformer

# 1. Загружаем ту же модель
model = SentenceTransformer('sentence-transformers/all-MiniLM-L6-v2')

# 2. Подключение к PostgreSQL
conn = psycopg2.connect(
    host="localhost",
    port=5432,
    dbname="biomed_db",
    user="postgres",
    password="postgrespassword"
)
cur = conn.cursor()


def search_articles(query_text: str, top_k: int = 3):
    print(f"\n🔎 Запрос: «{query_text}»")
    print("Векторизация запроса и поиск в pgvector...")

    # Превращаем вопрос в вектор
    query_emb = model.encode(query_text, normalize_embeddings=True).tolist()

    # 3. Косинусный поиск по HNSW индексу в PostgreSQL (оператор <=>)
    sql = """
          SELECT article_id, \
                 chunk_text, \
                 1 - (embedding <=> %s::vector) AS similarity
          FROM article_embeddings
          ORDER BY embedding <=> %s::vector
              LIMIT %s; \
          """

    cur.execute(sql, (query_emb, query_emb, top_k))
    results = cur.fetchall()

    print(f"Найдено топ-{top_k} релевантных фрагментов статей:\n")
    for i, (art_id, text, score) in enumerate(results, 1):
        print(f"--- Результат #{i} (Сходство: {score:.4f}, PMID: {art_id}) ---")
        print(text[:400] + "...\n")


if __name__ == "__main__":
    # Попробуйте любой вопрос на английском:
    search_articles("novel therapies for melanoma and skin cancer")
    search_articles("CRISPR Cas9 gene editing efficiency in cells")