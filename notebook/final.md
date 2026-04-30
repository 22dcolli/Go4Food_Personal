# Senior Design Project
## Final Project Notebook
01 May 2026

Assel Aljazwe \
Keifer Buss \
Daniel Collins \
Ishita Patel \
Megan Weir

### Synopsis of Project Goal(s)
One of our major goals in the project was to build a user-friendly application that helps users find restaurants and menu items by filtering out selected allergens and including selected dietary restrictions. With Go4Food, we focus on whether users can actually eat the food options being shown. Another goal was to create a real-world, full-stack application using relevant technologies such as Go for the backend, React for the frontend, and MySQL for the database. We also incorporated Docker to make building and running the application easier during development. For our MVP, we focused on restaurants in Laramie, Wyoming so the scope stayed manageable while still allowing us to build a working system with actual restaurant and menu data.

### Written Status Updates
- [Status Update 1](/status/status1.md)
- [Status Update 2](/status/status2.md)
- [Status Update 3](/status/status3.md)
- [Status Update 4](/status/status4.md)
- [Status Update 5](/status/status5.md)
- [Status Update 6](/status/status6.md)

### Videos Created

### Project Planning and Execution
#### Design Requirements
(MVP)
- [Dependency Diagram](/photos/FinalPlanningDep.png)
- [UI Prototype](/photos/UI_Prototype_Video.mp4)

#### Changes
While we were able to accomplish a lot with our application, we did run into some issues and hurdles that led to changes from our original MVP design. Some of these changes are as follows. First, some of the UI elements were changed in order to improve the user experience and due to time constraints. One of the UI elements that was changed was the filters tab, which in the final product contained allergen and dietary check boxes for the user to check, while the original idea was drop downs. Another change was the search bar. While we had originally hoped for a wider range of search options the user could utilize, our search bar is limited to what it will process. It will still process search terms related to the price, like “cheapest”, distance, like “near me”, and food items, which for our final product was still useful. While we had originally hoped to have better accuracy in our data collection, due to constraints and time limits, the accuracy of the data collection is limited by the information currently stored and retrieved by the database. We also do not have hours of operation or review filters, as we do not save this information in the database right now. We also had originally wanted to use full web scraping, however, due to funding and more accurate data, the data collection team transitioned to using AI agents. While this was different than we had planned, this allowed for designing a 3-step data pipeline, to provide more accuracy, and still utilized many APIs, such as Google Gemini, ChatGPT, ScraperAPI, and Google Places. While our project has changed, we hope to include the best original ideas, like including more restaurant information, in the future.

### Summary of Final Implementation
#### Design and Limitations
We aimed to design a web application that was simple to use, user friendly and intuitive. Searching should be quick and efficient with results that are filtered to the user selected preferences and sorted according to the relevant metrics. Although the usage of our app is simple, there were a few project complexities. Our project design contains three main complexities. We utilize web scraping for data collection, implement a weighting metrics algorithm to give the best possible results to the user based on chosen metrics, and the application is a full stack application.

The following are some of the limitations in our final implementation. Our application is limited to restaurant results in Laramie, Wyoming, and its data may be incomplete, specifically in missing allergen and price information. A major reason for the data limitation is that restaurant websites are inconsistent. Some menus are posted as images, PDFs, third-party ordering pages, or incomplete website pages. Due to this, fully automating accurate data collection was difficult within the project timeline. Additionally, it is locally hosted, so running it requires cloning the GitHub repo and installing the necessary dependencies.

#### Future Direction
In the future, we would expand our filter metrics to incorporate more items like cuisine or reviews, so that each user can have a customized preference for their diet. We also wanted to completely automate the data collection process from how we acquire the data and then it's entry into the database. Furthermore, changing search capabilities to allow the user to enter more into the search bar and provide more functionality with a potential machine learning model to help parse what the user is searching for and then what gets displayed or how it gets displayed on the results page. Along with that, having a machine learning model to help sort through food items and providing them with accurate dietary tags to make it cheaper to categorize food as we are currently using agents and API's which would be costly to maintain. Lastly, growing our app to include a favorites page that has favorited food items or restaurants, a way to provide suggestions to users, and creating an app for mobile devices. 

#### Statement of Work
Here's what each member completed:

### **Assel**

My main role in the project began with data retrieval and later shifted into database preparation, Results page development, integration support, and final MVP testing. Early in the project, I created the first version of our data collection/retrieval pipeline using a three-step process: discovery, extraction, and normalization. The discovery step focused on finding restaurants in Laramie, Wyoming and collecting important information such as restaurant names, addresses, latitude and longitude coordinates, websites and location details. The extraction step involved testing ways to pull menu information from restaurant websites using scraping APIs and AI-based tools (e.g. introducing ChatGPT AI Agent). The normalization step focused on cleaning and formatting the collected data so it could be used properly in our MySQL database.

As part of this work, I gathered an initial testing dataset with about 55 restaurants and roughly five items on the menu per restaurant. This was important because it gave the rest of the team usable data early in development, instead of having everyone wait for the full data retrieval process to be completed. The initial dataset allowed team members to test the database, backend routes, search functionality, guest/profile features, and frontend pages using realistic sample data. I also created the initial MySQL database schema to store the data from the pipeline, including restaurant information, menu items, allergens, dietary tags, and user-related information. Megan later helped by creating a script to automatically insert the initial sample data I retrieved, which made testing much easier for the rest of the project. Once the data retrieval foundation was set, I handed over the work to Daniel, who took it further by improving the pipeline with multiple funded API call subscriptions and more detailed AI Agent usage. Overall, his final dataset was very impressive, and his improvements helped make the data aspect of the project much stronger.

After setting the foundation for data retrieval, I worked with the group to identify which part of the project needed the most attention before the MVP deadline. We determined that the Results page had little to no work completed at that point, even though it was one of the most important aspects of the project. I spent multiple days researching the best way to show a searchable results list and a Google Maps display on the same page, since the page needed to show both returned menu items clearly while also placing the matching restaurants as pins on the map. Within about a week, I completed the main structure of the Results page, with the results list on the left and the Google Maps API display on the right. The Results page used restaurant coordinates from the database to place pins on the map and used the user’s location, when  permission was granted, to calculate distance to each restaurant. It was also connected to the database using the initial dataset I created for testing, so searches for items such as pizza, burger, or chicken returned multiple usable results. This helped other group members test their backend, profile/guest functionality, and search algorithm work directly through the frontend instead of working only with isolated code. Throughout the rest of the project, the Results page continued to be improved with better result cards, map interaction, sorting, filtering, website links, directions, and layout updates, with additional UI feedback and assistance from Ishita.

After completing my main work on data retrieval, database setup, and the Results page, I turned into a Flex team member to help make sure we reached the MVP deadline. I checked in and met with Daniel to make sure data collection was on track and that he had my support whenever it was needed. I also worked alongside Megan to help Keifer integrate his search algorithm into the main project code. We scheduled a debugging and integration meeting where we focused on connecting his isolated search logic with the working project and making sure it ran smoothly with the database and frontend before the MVP deadline. Towards the end, I worked alongside Ishita and Megan to review, test, debug, and push pull requests so that the main branch remained stable and ready to test at any time.


### **Keifer** 
was initially responsible for developing the backend, but due to workload in other courses, the group relegated his role to developing a functional search algorithm, as they initially considered the problem to be negligable in planning whereas the logistics in practice made it a large component to focus on. ...

### **Daniel**

### **Ishita**

### **Megan**
I worked on the following associated technical aspects of the project: Database, Backend, Frontend, and UI elements. I also helped review pull requests, and helped others with what they were working on.

For main application development, I created the base project and chose most of the tech stack components. This included the Go backend along with React through the Vite framework. I utilized Docker, as I had some limited experience prior to helping in the compiling of the project. This included individual Docker files for the backend and frontend, as well as a Docker Compose file to encompass the frontend, backend, and database, as well as any future dependencies we would need. I also incorporated CORS to the backend to enable secure communication between the frontend and backend.  

Within the Backend and Database services, I worked on integration. I set up the database connection, so the backend could talk to the database. I implemented a simple query and used seed data as Assel provided to test the integration. I also added the endpoints for the profile. This allowed the application to save, view, and edit user information to provide the user to save their preferences on their profile. Some of the endpoints related to the profile were endpoints to create a user, getting a user, deleting a user, and updating a user. These endpoints were used with POST, GET, PUT, and DELETE HTTP verbs. While not all these endpoints were used, they were important for a basic foundation, especially if in the future we wanted to allow the user to change their email or delete their account. For creating the profile, something else that was needed was password security. Assel’s database schema had the password as a hash, so within the handler of creating the profile, it was important to hash the password. Another important part of the endpoints was for logging in, which created a need for how login information is passed, saved, and verified. I added a login endpoint to validate the email was correct as well as comparing the password the user entered in and hashing it to the saved hashed password when the profile was created. Saving allergens and dietary restrictions required endpoints as well with GET and PUT endpoints so the user could save their allergens, change them later, view them, and extract them for searches. I also created the queries for the allergens to be saved to the specific user through their user ID which was taken from the JWT token. 

Within integration with the frontend and backend, I wanted to incorporate transferring certain data, such as the filter information and food/search information through query parameters. This allowed for easy communication from the frontend to the backend, and allowed for if a user wanted to share a search, they could share the link as it would have the search information. For security, the profile information was not shared through query parameters. As previously mentioned, when including the allergens to the search, I used JWT to validate the user, get a token, and then find the allergens via the user ID if the user is logged in. If the user was not logged in, the query parameters would pass any price, distance, allergen/dietary restrictions, and search entry the user wanted to include for the search. I also added the API calls on the frontend like creating users, getting user’s allergens, getting the user, and verifying user credentials. Authentication of the user is not needed to use the filters tab. When the user uses the application, it will check if the user is logged in by checking if there is a saved token. Assel also helped on many endpoints for gathering other user information that was important to the application. 

For the frontend, I worked on providing logic on UI elements. I also helped with setting up the beginning of page routing and file structure. Ishita and I worked together, so when Ishita would design UI elements, I would help with some of the following logic, so it would communicate with the backend to perform the needed action. I also helped in polishing UI elements, and worked on the beginnings of multi-screen support, so the application could still be accessible with different screen sizes.

