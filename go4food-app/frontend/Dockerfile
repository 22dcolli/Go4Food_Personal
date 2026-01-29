# Frontend Dockerfile

#https://react.dev/learn/build-a-react-app-from-scratch#vite
#https://docs.docker.com/compose/gettingstarted/
#https://vite.dev/guide/

FROM node:22-alpine
WORKDIR /app
COPY package*.json ./
RUN npm install
COPY . .
EXPOSE 5173
CMD ["npm", "run", "dev", "--", "--host", "0.0.0.0"]