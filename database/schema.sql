
-- 1. Tạo Database
IF NOT EXISTS (SELECT * FROM sys.databases WHERE name = 'GoChatDB')
BEGIN
    CREATE DATABASE GoChatDB;
END
GO

USE GoChatDB;
GO

-- 2. Tạo bảng (Users)
IF NOT EXISTS (SELECT * FROM sys.objects WHERE object_id = OBJECT_ID(N'[dbo].[Users]') AND type in (N'U'))
BEGIN
CREATE TABLE Users (
                       UserID INT PRIMARY KEY IDENTITY(1,1),
                       Username NVARCHAR(50) NOT NULL UNIQUE,
                       PasswordHash NVARCHAR(255) NOT NULL,
                       IsOnline BIT DEFAULT 0,
                       LastSeen DATETIME DEFAULT GETDATE(),
                       CreatedAt DATETIME DEFAULT GETDATE()
);
END
GO

-- 3. Tạo bảng (Messages)
IF NOT EXISTS (SELECT * FROM sys.objects WHERE object_id = OBJECT_ID(N'[dbo].[Messages]') AND type in (N'U'))
BEGIN
CREATE TABLE Messages (
                          MessageID BIGINT PRIMARY KEY IDENTITY(1,1),
                          SenderID INT NOT NULL,
                          Content NVARCHAR(MAX) NOT NULL,
                          CreatedAt DATETIME DEFAULT GETDATE(),
                          CONSTRAINT FK_Messages_Sender FOREIGN KEY (SenderID) REFERENCES Users(UserID)
);
END
GO

-- 4. dữ liệu mẫu
INSERT INTO Users (Username, PasswordHash, IsOnline)
VALUES ('admin', '123456', 1);
GO
