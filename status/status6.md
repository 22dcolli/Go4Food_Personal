# Senior Design Project
## Status Update \#6
20 March 2026

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Rose

## For each group member:
### Assel Alijazwe


### Daniel Collins


### Keifer Buss


### Ishita Patel


### Megan Rose
1. I planned on working on passing information via query parameters and also hoped to find a way to have an admin access page.

2. 

a) While looking at the GitHub commits, I first worked on adding functionality so the parameters were being passed to the backend as query parameters, which was helpful when adding additional parameters. I then fixed and organized the restaurant endpoints, and made sure it had the same structure as the profile endpoints for consistency. I then added the login endpoint. Since user data should be more secure than passing it through a query parameter, POST was used as the HTTP method, and when it needed validation, password hashing was added. To make the login more secure, JWT was added to create a token, and when we needed the user ID later on for things like user allergen information, we could decode the token of the current (signed in) user for the user ID through the payload. For login validation, the password hash that is stored in the database was then compared to the user entered password that was hashed. I also added API calls for creating a user, this was done by getting the user entered information and passing it to the backend to store in the database to be later accessed. I then added backend and frontend logic so the user can save allergen information, press a button to save preferences, which then will be added to the database. This push also included then being able to view the allergen information, the allergen information can also be updated. The allergen information was passed through the same query parameters. I then fixed how allergens were being passed in the handlers to the queries. With this then the backend logic was changed in the queries to exclude or include certain allergens or dietary restrictions. With this, I also approved pull requests and tried to be available to answer any questions. I also helped fix the issue Ishita ran into, so we could get the program to run on her computer.

b) I worked for an estimated 28 hours. Keifer and I met with our mentor, and we had a group meeting to discuss tasks remaining for our MVP and talking about the project in general. We also talked after senior design.

c) I did not complete the task I planned on of adding an admin access page, the tasks listed took precedence as they were more related to the MVP I felt.

3. In the next 2 weeks stretch, I plan on finishing any remaining MVP tasks. If there are no tasks to complete to achieve an MVP, I hope to look and speak with my group on stretch goals we may be able to complete. I also plan on working on the presentation.



### As a group:

1. 
2. Confidence Levels:

   Assel: /5

   Daniel: /5

   Keifer: /5

   Ishita: /5

   Megan: 4.5/5

   Average: /5

