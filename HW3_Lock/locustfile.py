from locust import FastHttpUser, task, between
import random

class AlbumUser(FastHttpUser):
    wait_time = between(0.5, 1)

    # GET : POST = 3 : 1
    @task(3)
    def get_albums(self):
        self.client.get("/albums")

    @task(1)
    def post_album(self):
        album = {
            "id": str(random.randint(1000, 9999)),
            "title": "Locust Test Album",
            "artist": "Locust",
            "price": 9.99
        }
        self.client.post("/albums", json=album)
