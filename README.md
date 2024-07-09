
# Forum-GO

Project developed by 4 computer science students which represents a discussion forum without any particular theme

## Features

- **Account Creation:** Allows users to create an account in the traditional way, via Google or GitHub.
- **Topics:** Ability to create, modify and delete discussion topics.
- **Administration:**
    - Permission management: Define user access rights.
    - Moderation: Delete posts or comments, block users.
    - Monitoring: Visualization of user activities (posts, comments, likes).
- **Post Filters:** Filtering system to facilitate search and navigation.
- **Report:**
    - Post reporting: Users can report inappropriate content.
    - User reporting: Report abusive behavior.
- **Security :**
    - Rate Limiting: Protection against denial of service attacks.
    - Encryption: Use of cipher suites to secure sensitive data.
    - Cookie management: Secure user authentication.
    - HTTPS: Secure communication via HTTPS with SSL certificates.


## Tech Stack

- **Backend :** Go (Golang)
- **Frontend :** HTML, CSS
- **Liaison Backend-Frontend :** JavaScript
- **Base de Données :** SQLite3


## Installation and Use

### Prerequisites

- Ide for Goland
- Docker

### Installation

1. Clone the repository:
```
git clone https://ytrack.learn.ynov.com/git/rcorenti/Forum.git
```

2. Moving in the folder :
```
cd Forum
```

### Docker

3. To build the docker :
```
docker build -t forum-app .
```

### Deployment

4. To launch the project :
```
docker run -p 443:443 forum-app
```

## License

This project is under the MIT license. See the LICENSE file for details.


## Contributing

This project is intended for school use and does not require outside contributions after the evaluation period. Therefore, no contributions are required or expected.


## Authors

- [@Corentin](https://ytrack.learn.ynov.com/git/rcorenti)
- [@Erwann](https://ytrack.learn.ynov.com/git/verwann)
- [@Hildrich](https://ytrack.learn.ynov.com/git/shildric)
- [@Melvin](https://ytrack.learn.ynov.com/git/fmelvin)

